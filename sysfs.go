package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	epbPath        = "/sys/devices/system/cpu/cpu0/power/energy_perf_bias"
	intelTurboPath = "/sys/devices/system/cpu/intel_pstate/no_turbo"
	amdBoostPath   = "/sys/devices/system/cpu/cpufreq/boost"
)

var epbLabels = []string{
	"0 - Maximum performance",
	"1 - Very high performance",
	"2 - High performance",
	"3 - Performance oriented",
	"4 - Balance performance",
	"5 - Slightly performance oriented",
	"6 - Balanced",
	"7 - Slightly power saving",
	"8 - Balance power",
	"9 - Power saving oriented",
	"10 - High power saving",
	"11 - Very high power saving",
	"12 - Aggressive power saving",
	"13 - Very aggressive power saving",
	"14 - Near maximum power saving",
	"15 - Maximum power saving",
}

type CPUState struct {
	HasGovernor        bool
	AvailableGovernors []string
	Governor           string

	HasEPP        bool
	AvailableEPPs []string
	EPP           string

	HasEPB bool
	EPB    string

	HasBoost      bool
	BoostPath     string
	BoostInverted bool // Intel uses no_turbo (1 = disabled, 0 = enabled)
	Boost         bool
}

func readFile(path, fallback string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}

	return strings.TrimSpace(string(data))
}

func readList(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	return strings.Fields(string(data))
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeSysfs(path, value string) error {
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}

	_, writeErr := file.WriteString(value)
	closeErr := file.Close()

	if writeErr != nil {
		return writeErr
	}

	return closeErr
}

func cpuPolicies() ([]string, error) {
	policies, err := filepath.Glob("/sys/devices/system/cpu/cpufreq/policy*")
	if err != nil {
		return nil, err
	}

	if len(policies) == 0 {
		return nil, fmt.Errorf("no CPU frequency policies found")
	}

	return policies, nil
}

func readCurrentState() CPUState {
	var state CPUState

	policies, err := cpuPolicies()
	if err != nil {
		return state
	}

	policy := policies[0]

	govPath := filepath.Join(policy, "scaling_governor")
	if fileExists(govPath) {
		state.HasGovernor = true
		state.Governor = readFile(govPath, "")
		state.AvailableGovernors = readList(filepath.Join(policy, "scaling_available_governors"))
		if len(state.AvailableGovernors) == 0 && state.Governor != "" {
			state.AvailableGovernors = []string{state.Governor}
		}
	}

	eppPath := filepath.Join(policy, "energy_performance_preference")
	if fileExists(eppPath) {
		state.HasEPP = true
		state.EPP = readFile(eppPath, "")
		state.AvailableEPPs = readList(filepath.Join(policy, "energy_performance_available_preferences"))
		if len(state.AvailableEPPs) == 0 && state.EPP != "" {
			state.AvailableEPPs = []string{state.EPP}
		}
	}

	if fileExists(epbPath) {
		state.HasEPB = true
		state.EPB = readFile(epbPath, "6")
	}

	if fileExists(intelTurboPath) {
		state.HasBoost = true
		state.BoostPath = intelTurboPath
		state.BoostInverted = true
		state.Boost = readFile(intelTurboPath, "0") == "0"
	} else if fileExists(amdBoostPath) {
		state.HasBoost = true
		state.BoostPath = amdBoostPath
		state.BoostInverted = false
		state.Boost = readFile(amdBoostPath, "1") == "1"
	}

	return state
}

func applySettings(governor, epp, epb, boost string) error {
	state := readCurrentState()

	if governor != "-" {
		if !state.HasGovernor || !slices.Contains(state.AvailableGovernors, governor) {
			return fmt.Errorf("invalid governor: %s", governor)
		}
	}

	if epp != "-" {
		if !state.HasEPP || !slices.Contains(state.AvailableEPPs, epp) {
			return fmt.Errorf("invalid EPP: %s", epp)
		}
	}

	if epb != "-" {
		epbValue, err := strconv.Atoi(epb)
		if !state.HasEPB || err != nil || epbValue < 0 || epbValue > 15 {
			return fmt.Errorf("invalid EPB: %s", epb)
		}
	}

	if boost != "-" && boost != "0" && boost != "1" {
		return fmt.Errorf("invalid boost value: %s", boost)
	}
	if boost != "-" && !state.HasBoost {
		return fmt.Errorf("turbo boost control not supported")
	}

	policies, err := cpuPolicies()
	if err != nil {
		return err
	}

	var errs []string

	if governor != "-" {
		for _, policy := range policies {
			path := filepath.Join(policy, "scaling_governor")
			if err := writeSysfs(path, governor); err != nil {
				errs = append(errs, fmt.Sprintf("Governor (%s): %v", policy, err))
			}
		}
	}

	if epp != "-" {
		for _, policy := range policies {
			path := filepath.Join(policy, "energy_performance_preference")
			if !fileExists(path) {
				continue
			}

			if err := writeSysfs(path, epp); err != nil {
				errs = append(errs, fmt.Sprintf("EPP (%s): %v", policy, err))
			}
		}
	}

	if epb != "-" {
		cpus, err := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*")
		if err != nil {
			errs = append(errs, err.Error())
		} else {
			for _, cpu := range cpus {
				path := filepath.Join(cpu, "power", "energy_perf_bias")
				if !fileExists(path) {
					continue
				}

				if err := writeSysfs(path, epb); err != nil {
					errs = append(errs, fmt.Sprintf("EPB (%s): %v", cpu, err))
				}
			}
		}
	}

	if boost != "-" {
		val := boost
		if state.BoostInverted {
			if boost == "1" {
				val = "0"
			} else {
				val = "1"
			}
		}

		if err := writeSysfs(state.BoostPath, val); err != nil {
			errs = append(errs, fmt.Sprintf("Turbo Boost (%s): %v", state.BoostPath, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("some settings could not be applied:\n\n%s", strings.Join(errs, "\n"))
	}

	return nil
}

func applyAsRoot(governor, epp, epb, boost string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	cmd := exec.Command("pkexec", executable, "--apply", governor, epp, epb, boost)
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = err.Error()
		}

		return fmt.Errorf("%s", message)
	}

	return nil
}
