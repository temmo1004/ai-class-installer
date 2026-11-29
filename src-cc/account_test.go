package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 裝過 GLM 版的人改裝帳號版：Z.AI 那組 env 一定要清掉，Git Bash 路徑要留著，其他設定不能動。
func TestWriteAccountSettingsClearsZAI(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(p, []byte(`{"env":{"ANTHROPIC_BASE_URL":"https://api.z.ai/api/anthropic","ANTHROPIC_AUTH_TOKEN":"k","ANTHROPIC_MODEL":"glm-4.5-flash","KEEP_ME":"1"},"theme":"dark"}`), 0o600)
	if err := writeAccountSettings(p, map[string]string{"CLAUDE_CODE_GIT_BASH_PATH": `C:\git\bash.exe`}); err != nil {
		t.Fatal(err)
	}
	m := readJSON(p)
	env := m["env"].(map[string]any)
	for _, k := range zaiEnvKeys {
		if _, ok := env[k]; ok {
			t.Errorf("%s 還在", k)
		}
	}
	if env["KEEP_ME"] != "1" || env["CLAUDE_CODE_GIT_BASH_PATH"] != `C:\git\bash.exe` || m["theme"] != "dark" {
		t.Errorf("動到不該動的：%v", m)
	}
}
