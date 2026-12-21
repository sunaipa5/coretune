# CoreTune

Minimal GTK4/Libadwaita app written in Go to manage Linux CPU governor, EPP, Intel EPB, and Turbo Boost settings via `sysfs`.

<div align="center">
<img src="assets/screenshot.png" width="500">
</div>

## Features

- Set CPU frequency scaling governor (`scaling_governor`)
- Set Energy Performance Preference (`energy_performance_preference`) on supported Intel and AMD CPUs
- Set Intel Energy Performance Bias (`energy_perf_bias`, 0–15)
- Toggle Turbo Boost (`intel_pstate/no_turbo` on Intel, `cpufreq/boost` on AMD)
- Reads available values dynamically from `sysfs`
- Automatically hides controls not supported by the current CPU or driver
- Uses `pkexec` only when applying changes

## Requirements

- Linux with `cpufreq` (`intel_pstate`, `amd-pstate-epp`, or `acpi-cpufreq`)
- GTK4 and Libadwaita
- PolicyKit (`pkexec`) for applying changes

## Installation

| Package |
| ------- |
| .rpm    |
| .deb    |
| .apk    |
| .tar.gz |

[Go releases](https://github.com/sunaipa5/coretune/releases)
