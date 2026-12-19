package inject

import "testing"

func TestNewDownloadURLs(t *testing.T) {
	presignedURL := "https://storage.yandexcloud.net/novadistrib/devpod?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=test&response-content-disposition=attachment"
	tests := []struct {
		name     string
		baseURL  string
		expected DownloadURLs
	}{
		{
			name:    "base url",
			baseURL: "https://github.com/releases/v0.8.8",
			expected: DownloadURLs{
				Base: "https://github.com/releases/v0.8.8",
				Amd:  "https://github.com/releases/v0.8.8/devpod-linux-amd64",
				Arm:  "https://github.com/releases/v0.8.8/devpod-linux-arm64",
			},
		},
		{
			name:    "base url with trailing slash",
			baseURL: "https://github.com/releases/v0.8.8/",
			expected: DownloadURLs{
				Base: "https://github.com/releases/v0.8.8/",
				Amd:  "https://github.com/releases/v0.8.8/devpod-linux-amd64",
				Arm:  "https://github.com/releases/v0.8.8/devpod-linux-arm64",
			},
		},
		{
			name:    "placeholder",
			baseURL: "https://storage.example.com/devpod-${BIN_NAME}?X-Amz-Signature=abc",
			expected: DownloadURLs{
				Base: "https://storage.example.com/devpod-${BIN_NAME}?X-Amz-Signature=abc",
				Amd:  "https://storage.example.com/devpod-devpod-linux-amd64?X-Amz-Signature=abc",
				Arm:  "https://storage.example.com/devpod-devpod-linux-arm64?X-Amz-Signature=abc",
			},
		},
		{
			name:    "presigned direct url",
			baseURL: presignedURL,
			expected: DownloadURLs{
				Base: presignedURL,
				Amd:  presignedURL,
				Arm:  presignedURL,
			},
		},
		{
			name:    "directory url with query",
			baseURL: "https://cdn.example.com/agents/?token=abc",
			expected: DownloadURLs{
				Base: "https://cdn.example.com/agents/?token=abc",
				Amd:  "https://cdn.example.com/agents/devpod-linux-amd64?token=abc",
				Arm:  "https://cdn.example.com/agents/devpod-linux-arm64?token=abc",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := NewDownloadURLs(test.baseURL)
			if *actual != test.expected {
				t.Fatalf("expected %+v, got %+v", test.expected, *actual)
			}
		})
	}
}

func TestGenerateScriptQuotesDownloadURLs(t *testing.T) {
	presignedURL := "https://storage.yandexcloud.net/novadistrib/devpod?X-Amz-Algorithm=AWS4-HMAC-SHA256&response-content-disposition=attachment"
	script, err := GenerateScript("export DEVPOD_AGENT_URL={{ .DownloadBase }}\nDOWNLOAD_AMD={{ .DownloadAmd }}", &Params{
		AgentRemotePath: "/usr/local/bin/devpod",
		DownloadURLs:    NewDownloadURLs(presignedURL),
	})
	if err != nil {
		t.Fatal(err)
	}

	expectedExport := "export DEVPOD_AGENT_URL='" + presignedURL + "'\nDOWNLOAD_AMD='" + presignedURL + "'"
	if script != expectedExport {
		t.Fatalf("expected %q, got %q", expectedExport, script)
	}
}
