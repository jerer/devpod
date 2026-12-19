package inject

import (
	"path"
	"strconv"
	"strings"

	"github.com/loft-sh/devpod/pkg/template"
)

func GenerateScript(script string, params *Params) (string, error) {
	rawCode, err := template.FillTemplate(script, map[string]string{
		"Command":         params.Command,
		"ExistsCheck":     params.ExistsCheck,
		"ExpectedVersion": params.ExpectedVersion,
		"InstallDir":      params.InstallDir(),
		"InstallFilename": params.InstallFilename(),
		"PreferDownload":  params.PreferDownload(),
		"ChmodPath":       params.ChmodPath(),
		"DownloadBase":    shellQuote(params.DownloadURLs.Base),
		"DownloadAmd":     shellQuote(params.DownloadURLs.Amd),
		"DownloadArm":     shellQuote(params.DownloadURLs.Arm),
	})
	if err != nil {
		return "", err
	}

	return stripCarriageReturns(rawCode), nil
}

type Params struct {
	Command         string
	AgentRemotePath string
	DownloadURLs    *DownloadURLs

	ExistsCheck         string
	ExpectedVersion     string
	PreferAgentDownload bool
	ShouldChmodPath     bool
}

func (p *Params) InstallDir() string {
	return path.Dir(p.AgentRemotePath)
}

func (p *Params) InstallFilename() string {
	return path.Base(p.AgentRemotePath)
}

func (p *Params) PreferDownload() string {
	return strconv.FormatBool(p.PreferAgentDownload)
}

func (p *Params) ChmodPath() string {
	return strconv.FormatBool(p.ShouldChmodPath)
}

func stripCarriageReturns(script string) string {
	return strings.ReplaceAll(script, "\r", "")
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
