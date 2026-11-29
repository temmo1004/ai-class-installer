package main

// Claude 帳號模式（v2.4，2026-11-29 種子計畫 C1）：裝 Claude Code，用學員自己的 Claude 訂閱登入，
// 不填金鑰、不接 Z.AI。觸發：--account，或安裝程式檔名含 claude-pro／account。

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// 之前裝過 GLM 版會留下這些；留著的話 Claude Code 會繼續連 Z.AI，帳號登入等於沒用。
var zaiEnvKeys = []string{
	"ANTHROPIC_BASE_URL", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_MODEL",
	"ANTHROPIC_DEFAULT_OPUS_MODEL", "ANTHROPIC_DEFAULT_SONNET_MODEL", "ANTHROPIC_DEFAULT_HAIKU_MODEL",
	"CLAUDE_CODE_SUBAGENT_MODEL", "API_TIMEOUT_MS", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC",
	"CLAUDE_CODE_AUTO_COMPACT_WINDOW",
}

func accountMode() bool {
	if *flagAccount {
		return true
	}
	exe, _ := os.Executable()
	b := strings.ToLower(filepath.Base(exe))
	return strings.Contains(b, "claude-pro") || strings.Contains(b, "account")
}

// 帳號模式的 settings.json：拿掉 Z.AI 那組 env，只留 Windows 的 Git Bash 路徑。
func writeAccountSettings(p string, extra map[string]string) error {
	m := readJSON(p)
	env, _ := m["env"].(map[string]any)
	if env == nil {
		env = map[string]any{}
	}
	for _, k := range zaiEnvKeys {
		delete(env, k)
	}
	for k, v := range extra {
		env[k] = v
	}
	if len(env) == 0 {
		delete(m, "env")
	} else {
		m["env"] = env
	}
	return writeJSON(p, m, 0o600)
}

func loggedIn(cc string) bool {
	out := output(cc, "", "auth", "status", "--json")
	var st struct {
		LoggedIn    bool   `json:"loggedIn"`
		AuthMethod  string `json:"authMethod"`
		APIProvider string `json:"apiProvider"`
	}
	if i := strings.Index(out, "{"); i >= 0 {
		out = out[i:]
	}
	return json.Unmarshal([]byte(out), &st) == nil && st.LoggedIn && st.APIProvider == "firstParty"
}

func runAccount() error {
	fmt.Println("  【1/4】安裝 Claude Code")
	fmt.Println("        第一次要下載約 120 MB，請不要關掉這個視窗")
	if _, err := installClaude(); err != nil {
		return err
	}
	cc := ccExe()
	fmt.Printf("        ✓ 裝好了（%s）\n", strings.TrimSpace(output(cc, "", "--version")))
	extra, err := platformDeps()
	if err != nil {
		return err
	}
	work := filepath.Join(home(), workName)
	if err := os.MkdirAll(work, 0o755); err != nil {
		return fmt.Errorf("建不了資料夾 %s：%v", work, err)
	}
	writeAgentNotes(work)
	fmt.Printf("        ✓ 工作資料夾：%s\n\n", work)

	fmt.Println("  【2/4】設定")
	if err := writeAccountSettings(filepath.Join(home(), ".claude", "settings.json"), extra); err != nil {
		return fmt.Errorf("寫不進 Claude Code 設定：%v", err)
	}
	if err := skipOnboarding(work); err != nil { // 跳過主題／信任資料夾畫面；登入下一步自己做
		return fmt.Errorf("寫不進 Claude Code 設定：%v", err)
	}
	fmt.Println("        ✓ 好了")
	fmt.Println()

	fmt.Println("  【3/4】登入你的 Claude 帳號（要 Pro 以上方案）")
	if loggedIn(cc) {
		fmt.Println("        ✓ 已經登入過了")
	} else {
		fmt.Println("        等一下瀏覽器會自己打開 → 用你的 Claude 帳號登入 → 按「授權」")
		fmt.Println("        瀏覽器沒有自己打開：把這個視窗裡出現的網址複製到瀏覽器")
		cmd := exec.Command(cc, "auth", "login", "--claudeai")
		cmd.Dir = work
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		cmd.Env = cleanEnv()
		cmd.Run()
		if !loggedIn(cc) {
			return fmt.Errorf("還沒登入成功：確認帳號是 Pro 以上方案，再點一次這個程式")
		}
		fmt.Println("        ✓ 登入成功")
	}
	fmt.Println()

	fmt.Println("  【4/4】測試：請 Claude 回一句話（約 10–30 秒）")
	if !*flagNoTest {
		t0 := time.Now()
		if out, err := runTestCC(cc, work); err != nil {
			fmt.Printf("        ! 測試沒過：%v\n        先繼續，打開後問它一句話試試。\n", err)
		} else {
			fmt.Printf("        ✓ Claude 回：%s（%.0f 秒）\n", out, time.Since(t0).Seconds())
		}
	}
	removeOldLaunchers()
	makeLauncher(cc, work, launcherName(toolCC))
	fmt.Printf("\n  全部好了！之後要再開：點桌面的「%s」\n", launcherName(toolCC))
	if *flagNoStart {
		return nil
	}
	fmt.Println("\n  正在打開 Claude Code …")
	time.Sleep(1500 * time.Millisecond)
	cmd := exec.Command(cc)
	cmd.Dir = work
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = cleanEnv()
	return cmd.Run()
}
