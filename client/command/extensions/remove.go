package extensions


import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/util"
	"github.com/spf13/cobra"
)

func ExtensionsRemoveCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	name := args[0]
	if name == "" {
		con.PrintErrorf("Extension name is required\n")
		return
	}
	confirm := false
	_ = forms.Confirm(fmt.Sprintf("Remove '%s' extension?", name), &confirm)
	if !confirm {
		return
	}
	found, err := RemoveExtensionByManifestName(name, con)
	if err != nil {
		con.PrintErrorf("Error removing extensions: %s\n", err)
		return
	}
	if !found {
		err = RemoveExtensionByCommandName(name, con)
		if err != nil {
			con.PrintErrorf("Error removing extension: %s\n", err)
			return
		} else {
			con.PrintInfof("Extension '%s' removed\n", name)
		}
	} else {
		con.PrintInfof("Extensions from %s removed\n", name)
	}
}

func RemoveExtensionByCommandName(commandName string, con *console.PhantomClient) error {
	if commandName == "" {
		return errors.New("command name is required")
	}
	if _, ok := loadedExtensions[commandName]; !ok {
		return errors.New("extension not loaded")
	}
	delete(loadedExtensions, commandName)
	extPath := filepath.Join(assets.GetExtensionsDir(), filepath.Base(commandName))
	if _, err := os.Stat(extPath); os.IsNotExist(err) {
		return nil
	}
	forceRemoveAll(extPath)
	return nil
}

func RemoveExtensionByManifestName(manifestName string, con *console.PhantomClient) (bool, error) {
	if manifestName == "" {
		return false, errors.New("command name is required")
	}
	if man, ok := loadedManifests[manifestName]; ok {
		var extPath string
		if man.RootPath != "" {
			extPath = man.RootPath
		} else {
			extPath = filepath.Join(assets.GetExtensionsDir(), filepath.Base(manifestName))
		}

		if _, err := os.Stat(extPath); os.IsNotExist(err) {
			return true, nil
		}

		if !strings.HasPrefix(extPath, assets.GetExtensionsDir()) {
			confirm := false
			_ = forms.Confirm(fmt.Sprintf("Remove '%s' extension directory from filesystem?", manifestName), &confirm)
			if !confirm {
				delete(loadedManifests, manifestName)
				for _, cmd := range man.ExtCommand {
					delete(loadedExtensions, cmd.CommandName)
				}
				return true, nil
			}
		}

		forceRemoveAll(extPath)
		delete(loadedManifests, manifestName)
		for _, cmd := range man.ExtCommand {
			delete(loadedExtensions, cmd.CommandName)
		}
		return true, nil
	}
	return false, nil
}

func forceRemoveAll(rootPath string) {
	util.ChmodR(rootPath, 0o600, 0o700)
	os.RemoveAll(rootPath)
}
