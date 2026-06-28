package settings


import (
	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/spf13/cobra"
)

func SettingsAutoAdultCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	var err error
	if con.Settings == nil {
		con.Settings, err = assets.LoadSettings()
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
	}
	con.Settings.AutoAdult = !con.Settings.AutoAdult
	con.PrintInfof("Auto Adult = %v\n", con.Settings.AutoAdult)
}

func IsUserAnAdult(con *console.PhantomClient) bool {
	return IsUserAnAdultWithPrompt(con, "This action is bad OPSEC, are you an adult?")
}

func IsUserAnAdultWithPrompt(con *console.PhantomClient, prompt string) bool {
	if GetAutoAdult(con) {
		return true
	}
	confirm := false
	_ = forms.Confirm(prompt, &confirm)
	return confirm
}

func GetAutoAdult(con *console.PhantomClient) bool {
	if con.Settings == nil {
		con.Settings, _ = assets.LoadSettings()
	}
	if con.Settings != nil {
		return con.Settings.AutoAdult
	}
	return false
}
