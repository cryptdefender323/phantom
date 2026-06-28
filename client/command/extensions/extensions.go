package extensions


import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func ExtensionsCmd(cmd *cobra.Command, con *console.PhantomClient) {
	if len(GetAllExtensionManifests()) > 0 {
		PrintExtensions(con)
	} else {
		con.PrintInfof("No extensions installed, use the 'armory' command to automatically install some\n")
	}
}

func PrintExtensions(con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Name",
		"Command Name",
		"Platforms",
		"Version",
		"Installed",
		"Extension Author",
		"Original Author",
		"Repository",
	})
	tw.SortBy([]table.SortBy{
		{Name: "Name", Mode: table.Asc},
	})
	tw.SetColumnConfigs([]table.ColumnConfig{
		{Number: 5, Align: text.AlignCenter},
	})

	installedManifests := getInstalledManifests()
	for _, extension := range loadedExtensions {
		installed := ""
		for _, installedManifest := range installedManifests {
			if extension.Manifest.RootPath == installedManifest.RootPath {
				installed = "✅"
				break
			}
		}
		tw.AppendRow(table.Row{
			extension.Manifest.Name,
			extension.CommandName,
			strings.Join(extensionPlatforms(extension), ",\n"),
			extension.Manifest.Version,
			installed,
			extension.Manifest.ExtensionAuthor,
			extension.Manifest.OriginalAuthor,
			extension.Manifest.RepoURL,
		})
	}
	con.Println(tw.Render())
}

func extensionPlatforms(extension *ExtCommand) []string {
	platforms := map[string]string{}
	for _, entry := range extension.Files {
		platforms[fmt.Sprintf("%s/%s", entry.OS, entry.Arch)] = ""
	}
	keys := []string{}
	for key := range platforms {
		keys = append(keys, key)
	}
	return keys
}

func getInstalledManifests() map[string]*ExtensionManifest {
	manifestPaths := assets.GetInstalledExtensionManifests()
	installedManifests := map[string]*ExtensionManifest{}
	for _, manifestPath := range manifestPaths {
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			continue
		}
		manifest := &ExtensionManifest{}
		err = json.Unmarshal(data, manifest)
		if err != nil {
			continue
		}
		manifest.RootPath = filepath.Dir(manifestPath)
		installedManifests[manifest.Name] = manifest
	}
	return installedManifests
}

func getTemporarilyLoadedManifests() map[string]*ExtensionManifest {
	tempManifests := map[string]*ExtensionManifest{}
	for name, manifest := range loadedManifests {
		tempManifests[name] = manifest
	}
	return tempManifests
}

func GetAllExtensionManifests() []string {
	manifestPaths := make(map[string]struct{})

	for _, manifest := range getInstalledManifests() {
		manifestPath := filepath.Join(manifest.RootPath, ManifestFileName)
		manifestPaths[manifestPath] = struct{}{}
	}

	for _, manifest := range getTemporarilyLoadedManifests() {
		manifestPath := filepath.Join(manifest.RootPath, ManifestFileName)
		manifestPaths[manifestPath] = struct{}{}
	}

	paths := make([]string, 0, len(manifestPaths))
	for path := range manifestPaths {
		paths = append(paths, path)
	}
	return paths
}

func ExtensionsCommandNameCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		results := []string{}
		for _, manifest := range loadedExtensions {
			results = append(results, manifest.CommandName)
			results = append(results, manifest.Help)
		}

		return carapace.ActionValuesDescribed(results...).Tag("extension commands")
	})
}

func ManifestCompleter() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		results := []string{}
		for k := range loadedManifests {
			results = append(results, k)
		}
		return carapace.ActionValues(results...).Tag("extensions")
	})
}
