package main

import (
	"strconv"

	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/glib"
	"codeberg.org/puregotk/puregotk/v4/gobject"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

func findIndex(values []string, current string) uint32 {
	for i, value := range values {
		if value == current {
			return uint32(i)
		}
	}

	return 0
}

func makeComboRow(title, subtitle string, values []string) *adw.ComboRow {
	row := adw.NewComboRow()
	row.SetTitle(title)
	row.SetSubtitle(subtitle)
	row.SetModel(gtk.NewStringList(values))

	return row
}

func activate(app *adw.Application) {
	window := adw.NewApplicationWindow(&app.Application)
	window.SetTitle("CPU Tuner")
	window.SetSizeRequest(750, 520)
	window.SetResizable(false)

	toastOverlay := adw.NewToastOverlay()
	window.SetContent(&toastOverlay.Widget)

	header := adw.NewHeaderBar()

	applyButton := gtk.NewButtonWithLabel("Apply")
	applyButton.AddCssClass("suggested-action")
	applyButton.SetSensitive(false)
	header.PackStart(&applyButton.Widget)

	refreshButton := gtk.NewButtonFromIconName("view-refresh-symbolic")
	refreshButton.AddCssClass("flat")
	refreshButton.SetTooltipText("Refresh settings")
	header.PackEnd(&refreshButton.Widget)

	aboutButton := gtk.NewButtonFromIconName("help-about-symbolic")
	aboutButton.AddCssClass("flat")
	aboutButton.SetTooltipText("About")
	header.PackEnd(&aboutButton.Widget)

	aboutCallback := func(_ gtk.Button) {
		about := adw.NewAboutDialog()
		about.SetApplicationName(appName)
		about.SetApplicationIcon("coretune-symbolic")
		about.SetVersion(Version)
		about.SetDeveloperName("Sunaipa")
		about.SetDevelopers([]string{"Sunaipa"})
		about.SetWebsite("https://github.com/sunaipa5/coretune")
		about.SetIssueUrl("https://github.com/sunaipa5/coretune/issues")
		about.SetLicenseType(gtk.LicenseMitX11Value)
		about.Present(&window.Widget)
		about.SetContentHeight(480)
		about.SetContentWidth(360)
	}
	aboutButton.ConnectClicked(&aboutCallback)

	toolbar := adw.NewToolbarView()
	toolbar.AddTopBar(&header.Widget)
	toastOverlay.SetChild(&toolbar.Widget)

	contentBox := gtk.NewBox(gtk.OrientationVerticalValue, 24)
	contentBox.SetMarginTop(24)
	contentBox.SetMarginBottom(24)
	contentBox.SetMarginStart(16)
	contentBox.SetMarginEnd(16)

	state := readCurrentState()

	governorGroup := adw.NewPreferencesGroup()
	governorGroup.SetTitle("CPU Governor")
	governorGroup.SetDescription("Control the CPU frequency scaling governor.")
	governorRow := makeComboRow("CPU Governor", "Active frequency scaling policy", state.AvailableGovernors)
	governorGroup.Add(&governorRow.Widget)
	governorGroup.SetVisible(state.HasGovernor)

	eppGroup := adw.NewPreferencesGroup()
	eppGroup.SetTitle("Energy Performance Preference")
	eppGroup.SetDescription("Configure the hardware P-states performance preference.")
	eppRow := makeComboRow("Energy Performance Preference", "Balanced between speed and power efficiency", state.AvailableEPPs)
	eppGroup.Add(&eppRow.Widget)
	eppGroup.SetVisible(state.HasEPP)

	epbGroup := adw.NewPreferencesGroup()
	epbGroup.SetTitle("Energy Performance Bias")
	epbGroup.SetDescription("Choose a hint between performance and power saving (Intel).")
	epbRow := makeComboRow("Energy Performance Bias", "0 = performance, 15 = power saving", epbLabels)
	epbGroup.Add(&epbRow.Widget)
	epbGroup.SetVisible(state.HasEPB)

	boostGroup := adw.NewPreferencesGroup()
	boostGroup.SetTitle("Turbo Boost")
	boostGroup.SetDescription("Allow the CPU to exceed its base clock frequency.")
	boostRow := adw.NewSwitchRow()
	boostRow.SetTitle("Enable Turbo Boost")
	boostRow.SetSubtitle("Disabling lowers heat and power draw under load")
	boostGroup.Add(&boostRow.Widget)
	boostGroup.SetVisible(state.HasBoost)

	contentBox.Append(&governorGroup.Widget)
	contentBox.Append(&eppGroup.Widget)
	contentBox.Append(&epbGroup.Widget)
	contentBox.Append(&boostGroup.Widget)

	if !state.HasGovernor && !state.HasEPP && !state.HasEPB && !state.HasBoost {
		emptyGroup := adw.NewPreferencesGroup()
		emptyGroup.SetTitle("Unsupported Hardware or Driver")
		emptyGroup.SetDescription("No configurable cpufreq or power interfaces were found in sysfs.")
		contentBox.Append(&emptyGroup.Widget)
	}

	clamp := adw.NewClamp()
	clamp.SetMaximumSize(700)
	clamp.SetChild(&contentBox.Widget)

	scroll := gtk.NewScrolledWindow()
	scroll.SetPolicy(gtk.PolicyNeverValue, gtk.PolicyAutomaticValue)
	scroll.SetChild(&clamp.Widget)

	toolbar.SetContent(&scroll.Widget)

	original := state

	syncUI := func(s CPUState) {
		if s.HasGovernor {
			governorRow.SetModel(gtk.NewStringList(s.AvailableGovernors))
			governorRow.SetSelected(findIndex(s.AvailableGovernors, s.Governor))
		}
		governorGroup.SetVisible(s.HasGovernor)

		if s.HasEPP {
			eppRow.SetModel(gtk.NewStringList(s.AvailableEPPs))
			eppRow.SetSelected(findIndex(s.AvailableEPPs, s.EPP))
		}
		eppGroup.SetVisible(s.HasEPP)

		if s.HasEPB {
			if n, err := strconv.Atoi(s.EPB); err == nil && n >= 0 && n <= 15 {
				epbRow.SetSelected(uint32(n))
			} else {
				epbRow.SetSelected(6)
			}
		}
		epbGroup.SetVisible(s.HasEPB)

		if s.HasBoost {
			boostRow.SetActive(s.Boost)
		}
		boostGroup.SetVisible(s.HasBoost)
	}

	selectedValues := func() (string, string, string, string) {
		g, p, b, t := "-", "-", "-", "-"

		if state.HasGovernor && len(state.AvailableGovernors) > 0 {
			idx := int(governorRow.GetSelected())
			if idx >= 0 && idx < len(state.AvailableGovernors) {
				g = state.AvailableGovernors[idx]
			}
		}

		if state.HasEPP && len(state.AvailableEPPs) > 0 {
			idx := int(eppRow.GetSelected())
			if idx >= 0 && idx < len(state.AvailableEPPs) {
				p = state.AvailableEPPs[idx]
			}
		}

		if state.HasEPB {
			b = strconv.Itoa(int(epbRow.GetSelected()))
		}

		if state.HasBoost {
			if boostRow.GetActive() {
				t = "1"
			} else {
				t = "0"
			}
		}

		return g, p, b, t
	}

	updateApplyState := func() {
		g, p, b, t := selectedValues()

		govChanged := state.HasGovernor && g != original.Governor
		eppChanged := state.HasEPP && p != original.EPP
		epbChanged := state.HasEPB && b != original.EPB
		boostChanged := state.HasBoost && ((t == "1") != original.Boost)

		applyButton.SetSensitive(govChanged || eppChanged || epbChanged || boostChanged)
	}

	syncUI(state)

	notifyCallback := func(_ gobject.Object, _ uintptr) {
		updateApplyState()
	}

	governorRow.ConnectNotify(&notifyCallback)
	eppRow.ConnectNotify(&notifyCallback)
	epbRow.ConnectNotify(&notifyCallback)
	boostRow.ConnectNotify(&notifyCallback)

	refreshCallback := func(_ gtk.Button) {
		state = readCurrentState()
		original = state
		syncUI(state)
		updateApplyState()
		toastOverlay.AddToast(adw.NewToast("Settings refreshed"))
	}
	refreshButton.ConnectClicked(&refreshCallback)

	applyCallback := func(_ gtk.Button) {
		g, p, b, t := selectedValues()

		applyButton.SetSensitive(false)
		toastOverlay.AddToast(adw.NewToast("Waiting for authentication..."))

		go func() {
			err := applyAsRoot(g, p, b, t)

			var idleCb glib.SourceFunc = func(uintptr) bool {
				if err != nil {
					errText := err.Error()
					errToast := adw.NewToast("Error: " + errText)
					errToast.SetTimeout(8)
					errToast.SetButtonLabel("Copy")

					copyCb := func(_ adw.Toast) {
						window.GetClipboard().SetText(errText)
					}
					errToast.ConnectButtonClicked(&copyCb)

					toastOverlay.AddToast(errToast)
					updateApplyState()
					return false
				}

				state = readCurrentState()
				original = state
				syncUI(state)
				toastOverlay.AddToast(adw.NewToast("Settings applied successfully"))
				updateApplyState()
				return false
			}

			glib.IdleAdd(&idleCb, 0)
		}()
	}
	applyButton.ConnectClicked(&applyCallback)

	window.Present()
}
