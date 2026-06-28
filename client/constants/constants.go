package constants


const (
	KeepAliveStr = "keepalive"
)

const (
	LastUpdateCheckFileName = "last_update_check"
)

const (
	ImplantMenu = "implant"
	ServerMenu  = ""
)

const (
	UpdateStr = "update"
	VersionStr = "version"

	EventStr = "event"

	ServerErrorStr = "server-error"

	SessionOpenedEvent = "session-connected"
	SessionClosedEvent = "session-disconnected"
	SessionUpdateEvent = "session-updated"

	JoinedEvent = "client-joined"
	LeftEvent = "client-left"

	CanaryEvent = "canary"

	WatchtowerEvent = "watchtower"

	JobStartedEvent = "job-started"
	JobStoppedEvent = "job-stopped"

	BuildEvent = "build"

	BuildCompletedEvent = "build-completed"

	ProfileEvent = "profile"

	WebsiteEvent = "website"

	LootAddedEvent = "loot-added"

	LootRemovedEvent = "loot-removed"

	BeaconRegisteredEvent = "beacon-registered"

	BeaconTaskResultEvent = "beacon-taskresult"

	ExternalBuildEvent          = "external-build"
	AcknowledgeBuildEvent       = "external-acknowledge"
	ExternalBuildFailedEvent    = "external-build-failed"
	ExternalBuildCompletedEvent = "external-build-completed"

	TrafficEncoderTestProgressEvent = "traffic-encoder-test-progress"

	CrackstationConnected    = "crackstation-connected"
	CrackstationDisconnected = "crackstation-disconnected"

	CrackBenchmark   = "crack-benchmark"
	CrackStatusEvent = "crack-status"

	WireGuardNewPeer            = "wireguard-newpeer"
	MultiplayerWireGuardNewPeer = "multiplayer-wireguard-newpeer"
	MultiplayerWireGuardRemoved = "multiplayer-wireguard-removed"

	AIConversationEvent = "ai-conversation"

	ClientToastEvent = "client-toast"
)

const (
	OperatorsStr       = "operators"
	NewOperatorStr     = "new-operator"
	KickOperatorStr    = "kick-operator"
	MultiplayerModeStr = "multiplayer"

	SessionsStr        = "sessions"
	BackgroundStr      = "background"
	InfoStr            = "info"
	UseStr             = "use"
	TaskmanyStr        = "taskmany"
	ReconfigStr        = "reconfig"
	PruneStr           = "prune"
	TasksStr           = "tasks"
	CancelStr          = "cancel"
	GenerateStr        = "generate"
	C2GenerateStr      = "generate"
	RegenerateStr      = "regenerate"
	CompilerInfoStr    = "info"
	ProfilesStr        = "profiles"
	BeaconStr          = "beacon"
	BeaconsStr         = "beacons"
	WatchStr           = "watch"
	SettingsStr        = "settings"
	SearchStr          = "search"
	TrafficEncodersStr = "traffic-encoders"
	C2ProfileStr       = "c2profiles"
	ImportC2ProfileStr = "import"
	ExportC2ProfileStr = "export"
	CertificatesStr    = "certificates"


	NewStr     = "new"
	AddStr     = "add"
	StartStr   = "start"
	StopStr    = "stop"
	SetStr     = "set"
	UnsetStr   = "unset"
	SaveStr    = "save"
	ReloadStr  = "reload"
	LoadStr    = "load"
	TablesStr  = "tables"
	DetailsStr = "details"
	GraphStr   = "graph"
	EnableStr  = "enable"
	DisableStr = "disable"
	ModifyStr  = "modify"
	RefreshStr = "refresh"
	ResetStr   = "reset"

	LootStr       = "loot"
	LootLocalStr  = "local"
	LootRemoteStr = "remote"
	FetchStr      = "fetch"
	CredsStr      = "creds"
	FileStr       = "file"

	RenameStr = "rename"

	ImplantBuildsStr = "implants"
	CanariesStr      = "canaries"

	JobsStr        = "jobs"
	MtlsStr        = "mtls"
	WGStr          = "wg"
	DnsStr         = "dns"
	HttpStr        = "http"
	HttpsStr       = "https"
	NamedPipeStr   = "named-pipe"
	TCPListenerStr = "tcp"
	UDPListenerStr = "udp"

	MsfStr       = "msf"
	MsfInjectStr = "msf-inject"

	PsStr            = "ps"
	PingStr          = "ping"
	KillStr          = "kill"
	TerminateStr     = "terminate"
	ServicesStr      = "services"
	ServicesInfoStr  = "info"
	ServicesStopStr  = "stop"
	ServicesStartStr = "start"

	GetPIDStr = "getpid"
	GetUIDStr = "getuid"
	GetGIDStr = "getgid"
	WhoamiStr = "whoami"

	ShellStr           = "shell"
	ExecuteStr         = "execute"
	ExecuteChildrenStr = "children"

	LsStr       = "ls"
	MvStr       = "mv"
	CpStr       = "cp"
	RmStr       = "rm"
	StageStr    = "stage"
	MkdirStr    = "mkdir"
	CdStr       = "cd"
	PwdStr      = "pwd"
	AIStr       = "ai"
	AIConfigStr = "ai-config"
	DocsStr     = "docs"
	CatStr      = "cat"
	EditStr     = "edit"
	HexEditStr  = "hex-edit"
	DownloadStr = "download"
	HeadStr     = "head"
	TailStr     = "tail"
	GrepStr     = "grep"
	UploadStr   = "upload"
	IfconfigStr = "ifconfig"
	NetstatStr  = "netstat"
	ChmodStr    = "chmod"
	ChownStr    = "chown"
	ChtimesStr  = "chtimes"
	MountStr    = "mount"

	MemfilesStr = "memfiles"

	ProcdumpStr         = "procdump"
	ImpersonateStr      = "impersonate"
	RunAsStr            = "runas"
	ElevateStr          = "elevate"
	GetSystemStr        = "getsystem"
	RevToSelfStr        = "rev2self"
	ExecuteAssemblyStr  = "execute-assembly"
	ExecuteShellcodeStr = "execute-shellcode"
	MigrateStr          = "migrate"
	SideloadStr         = "sideload"
	SpawnDllStr         = "spawndll"
	ExtensionsStr       = "extensions"
	InstallStr          = "install"
	ListStr             = "list"
	ArmoryStr           = "armory"
	AliasesStr          = "aliases"
	StageListenerStr    = "stage-listener"

	WebsitesStr       = "websites"
	RmWebContentStr   = "rm-content"
	AddWebContentStr  = "add-content"
	WebContentTypeStr = "content-type"

	ScreenshotStr         = "screenshot"
	PsExecStr             = "psexec"
	BackdoorStr           = "backdoor"
	MakeTokenStr          = "make-token"
	EnvStr                = "env"
	RegistryStr           = "registry"
	RegistryReadStr       = "read"
	RegistryWriteStr      = "write"
	RegistryListSubStr    = "list-subkeys"
	RegistryListValuesStr = "list-values"
	RegistryCreateKeyStr  = "create"
	RegistryDeleteKeyStr  = "delete"
	RegistryReadHiveStr   = "hive"
	PivotsStr             = "pivots"
	WgConfigStr           = "wg-config"
	WgSocksStr            = "wg-socks"
	WgPortFwdStr          = "wg-portfwd"
	MonitorStr            = "monitor"
	MonitorConfigStr      = "config"
	MCPStr                = "mcp"
	SSHStr                = "ssh"
	DLLHijackStr          = "dllhijack"
	InteractiveStr        = "interactive"
	CloseStr              = "close"
	WasmStr               = "wasm"

	PortfwdStr  = "portfwd"
	Socks5Str   = "socks5"
	RportfwdStr = "rportfwd"

	ReactionStr = "reaction"

	HostsStr = "hosts"
	IOCStr   = "ioc"

	LicensesStr = "licenses"

	GetPrivsStr = "getprivs"
	ConnectStr  = "connect"

	ShikataGaNai         = "shikata-ga-nai"
	ShellcodeEncodersStr = "shellcode-encoders"

	Cursed         = "cursed"
	CursedChrome   = "chrome"
	CursedConsole  = "console"
	CursedElectron = "electron"
	CursedEdge     = "edge"
	CursedCookies  = "cookies"

	BuildersStr = "builders"

	CrackStr         = "crack"
	StationsStr      = "stations"
	WordlistsStr     = "wordlists"
	RulesStr         = "rules"
	Hcstat2Str       = "hcstat2"
	DefaultC2Profile = "default"
)

const (
	GenericHelpGroup  = "Generic"
	NetworkHelpGroup  = "Network"
	PayloadsHelpGroup = "Payload"
	DataHelpGroup     = "Data"
	PhantomHelpGroup   = "Phantom"

	PhantomCoreHelpGroup = "Core"
	InfoHelpGroup       = "Info"
	FilesystemHelpGroup = "Filesystem"
	ExecutionHelpGroup  = "Execution"
	PrivilegesHelpGroup = "Privileges"
	ProcessHelpGroup    = "Process"

	AliasHelpGroup     = "Phantom - 3rd Party macros"
	ExtensionHelpGroup = "Phantom - 3rd Party extensions"

	PhantomWinHelpGroup   = "Phantom - Windows"
	MultiplayerHelpGroup = "Multiplayer"
)

const (
	SessionCmdsFilter   = "session"
	BeaconCmdsFilter    = "beacon"
	WindowsCmdsFilter   = "windows"
	WireguardCmdsFilter = "wireguard"
)

const (
	UserColonHashNewlineFormat = "user:hash"
	HashNewlineFormat          = "hash"
	CSVFormat                  = "csv"
)
