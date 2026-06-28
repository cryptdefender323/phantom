package cli


import (
	"fmt"
	"sort"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/forms"
)

func selectConfig() (string, *assets.ClientConfig) {
	configs := assets.GetConfigs()

	if len(configs) == 0 {
		return "", nil
	}

	if len(configs) == 1 {
		for key, config := range configs {
			return key, config
		}
	}

	keys := make([]string, 0, len(configs))
	for key := range configs {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	selection := keys[0]
	err := forms.Select("Select a server:", keys, &selection)
	if err != nil {
		fmt.Println(err.Error())
		return "", nil
	}

	return selection, configs[selection]
}
