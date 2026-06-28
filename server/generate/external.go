package generate


import (
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
)

func PhantomExternal(name string, config *clientpb.ImplantConfig) (*clientpb.ExternalImplantConfig, error) {
	config.IncludeMTLS = config.IncludeMTLS || models.IsC2Enabled([]string{"mtls"}, config.C2)
	config.IncludeWG = config.IncludeWG || models.IsC2Enabled([]string{"wg"}, config.C2)
	config.IncludeHTTP = config.IncludeHTTP || models.IsC2Enabled([]string{"http", "https"}, config.C2)
	config.IncludeDNS = config.IncludeDNS || models.IsC2Enabled([]string{"dns"}, config.C2)
	config.IncludeNamePipe = config.IncludeNamePipe || models.IsC2Enabled([]string{"namedpipe"}, config.C2)
	config.IncludeTCP = config.IncludeTCP || models.IsC2Enabled([]string{"tcppivot"}, config.C2)

	if config.IsSharedLib {
		switch config.GOOS {
		case WINDOWS:
			config.Extension = ".dll"
		case DARWIN:
			config.Extension = ".dylib"
		case LINUX:
			config.Extension = ".so"
		}
	} else {
		if config.GOOS == WINDOWS {
			config.Extension = ".exe"
		}
	}

	build, err := GenerateConfig(name, config)
	if err != nil {
		return nil, err
	}
	config, err = db.SaveImplantConfig(config)
	if err != nil {
		return nil, err
	}

	build.ImplantConfigID = config.ID
	implantBuild, err := db.SaveImplantBuild(build)
	if err != nil {
		return nil, err
	}

	return &clientpb.ExternalImplantConfig{
		Config: config,
		Build:  implantBuild,
	}, nil
}
