package view

import (
	"context"
	"slices"
	"strings"

	"github.com/Breina/Jenking/internal/domain/jmodel"
	"github.com/Breina/Jenking/internal/tui/component"
	tea "github.com/charmbracelet/bubbletea"
)

// fetchJobParams returns a tea.Cmd that fetches parameter definitions for a
// job. When sourceBuild is set, each definition's default becomes the value
// that build ran with, so triggering again keeps its arguments. A value the
// form cannot show unchanged keeps the job default instead: passwords, which
// Jenkins never exposes, a choice the job no longer offers, and text the
// single-line field would cut or flatten. If the build's values cannot be
// read, the form opens with the job defaults.
func fetchJobParams(client jmodel.JenkinsClient, nc NavigationContext, sourceBuild int) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		params, err := client.GetJobParameters(ctx, nc.JobPath())
		if err != nil || sourceBuild == 0 || len(params) == 0 {
			return JobParamsMsg{NC: nc, Params: params, Err: err}
		}
		values, err := client.GetBuildParameters(ctx, nc.JobPath(), sourceBuild)
		if err != nil {
			return JobParamsMsg{NC: nc, Params: params}
		}
		for i, p := range params {
			value, ok := values[p.Name]
			if !ok || !formShowsUnchanged(p, value) {
				continue
			}
			params[i].Default = value
		}
		return JobParamsMsg{NC: nc, Params: params, SourceBuild: sourceBuild}
	}
}

// formShowsUnchanged reports whether the parameter form can hold value for p
// exactly as given, so submitting it reproduces the earlier build.
func formShowsUnchanged(p jmodel.ParameterDefinition, value string) bool {
	switch p.Type {
	case jmodel.ParamTypePassword:
		return false
	case jmodel.ParamTypeChoice:
		return slices.Contains(p.Choices, value)
	case jmodel.ParamTypeString:
		return len([]rune(value)) <= component.TextFieldCharLimit && !strings.ContainsAny(value, "\r\n")
	}
	return true
}

// triggerBuild returns a tea.Cmd that triggers a build with the given parameters.
func triggerBuild(client jmodel.JenkinsClient, nc NavigationContext, params map[string]string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.TriggerBuild(context.Background(), nc.JobPath(), params)
		return TriggerBuildResultMsg{NC: nc, Err: err}
	}
}

// triggerScan returns a tea.Cmd that starts a container's repository scan. It
// posts to the same /build endpoint a job does — for a multibranch project or
// folder, that endpoint means "scan now" — but reports its own result type, so
// the caller does not wait for a build number that will never exist.
func triggerScan(client jmodel.JenkinsClient, nc NavigationContext, jobPath string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.TriggerBuild(context.Background(), jobPath, nil)
		return TriggerScanResultMsg{NC: nc, JobPath: jobPath, Err: err}
	}
}

// replayBuild returns a tea.Cmd that replays a build using the given Groovy script.
func replayBuild(client jmodel.JenkinsClient, nc NavigationContext, sourceBuildNum int, script string) tea.Cmd {
	return func() tea.Msg {
		err := client.ReplayBuild(context.Background(), nc.JobPath(), sourceBuildNum, script)
		return TriggerBuildResultMsg{NC: nc, Err: err}
	}
}
