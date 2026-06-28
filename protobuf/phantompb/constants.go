package phantompb

import (
	"google.golang.org/protobuf/proto"
)


const (

	MsgRegister = uint32(1 + iota)

	MsgTaskReq

	MsgPing

	MsgKillSessionReq

	MsgLsReq
	MsgLs

	MsgDownloadReq
	MsgDownload

	MsgUploadReq
	MsgUpload

	MsgCdReq

	MsgPwdReq
	MsgPwd

	MsgRmReq
	MsgRm

	MsgMkdirReq
	MsgMkdir

	MsgPsReq
	MsgPs

	MsgShellReq
	MsgShell

	MsgTunnelData
	MsgTunnelClose

	MsgProcessDumpReq
	MsgProcessDump
	MsgImpersonateReq
	MsgImpersonate
	MsgRunAsReq
	MsgRunAs
	MsgRevToSelf
	MsgRevToSelfReq
	MsgInvokeGetSystemReq
	MsgGetSystem
	MsgInvokeExecuteAssemblyReq
	MsgExecuteAssemblyReq
	MsgExecuteAssembly
	MsgInvokeMigrateReq

	MsgSideloadReq
	MsgSideload

	MsgSpawnDllReq
	MsgSpawnDll

	MsgIfconfigReq
	MsgIfconfig

	MsgExecuteReq

	MsgTerminateReq

	MsgTerminate

	MsgScreenshotReq

	MsgScreenshot

	MsgNetstatReq


	MsgPivotStartListenerReq
	MsgPivotStopListenerReq
	MsgPivotListenersReq
	MsgPivotListeners
	MsgPivotPeerPing
	MsgPivotServerPing
	MsgPivotServerKeyExchange
	MsgPivotPeerEnvelope
	MsgPivotPeerFailure
	MsgPivotSessionEnvelope

	MsgStartServiceReq
	MsgStartService
	MsgStopServiceReq
	MsgRemoveServiceReq
	MsgMakeTokenReq
	MsgMakeToken
	MsgEnvReq
	MsgEnvInfo
	MsgSetEnvReq
	MsgSetEnv
	MsgExecuteWindowsReq
	MsgRegistryReadReq
	MsgRegistryWriteReq
	MsgRegistryCreateKeyReq

	MsgWGStartPortFwdReq
	MsgWGStopPortFwdReq
	MsgWGStartSocksReq
	MsgWGStopSocksReq
	MsgWGListForwardersReq
	MsgWGListSocksReq

	MsgPortfwdReq
	MsgPortfwd

	MsgSocksData

	MsgReconfigureReq

	MsgReconfigure

	MsgUnsetEnvReq

	MsgSSHCommandReq

	MsgGetPrivsReq

	MsgRegistrySubKeysListReq
	MsgRegistryListValuesReq
	MsgRegisterExtensionReq

	MsgCallExtensionReq
	MsgListExtensionsReq

	MsgBeaconRegister
	MsgBeaconTasks

	MsgOpenSession
	MsgCloseSession

	MsgRegistryDeleteKeyReq

	MsgMvReq
	MsgMv

	MsgCurrentTokenOwnerReq
	MsgCurrentTokenOwner
	MsgInvokeInProcExecuteAssemblyReq

	MsgRportFwdStopListenerReq

	MsgRportFwdStartListenerReq

	MsgRportFwdListener

	MsgRportFwdListeners

	MsgRportFwdListenersReq

	MsgRPortfwdReq

	MsgChmodReq
	MsgChmod
	MsgChownReq
	MsgChown
	MsgChtimesReq
	MsgChtimes

	MsgMemfilesListReq

	MsgMemfilesAddReq
	MsgMemfilesAdd

	MsgMemfilesRmReq
	MsgMemfilesRm

	MsgRegisterWasmExtensionReq
	MsgDeregisterWasmExtensionReq
	MsgRegisterWasmExtension
	MsgListWasmExtensionsReq
	MsgListWasmExtensions
	MsgExecWasmExtensionReq
	MsgExecWasmExtension

	MsgCpReq
	MsgCp

	MsgGrepReq

	MsgServicesReq
	MsgServiceDetailReq
	MsgStartServiceByNameReq

	MsgRegistryReadHiveReq

	MsgMountReq

	MsgShellResizeReq

	MsgExecuteChildrenReq
)

const (
	PortFwdProtoTCP = 1
	PortFwdProtoUDP = 2

	RegistryTypeBinary = 1
	RegistryTypeString = 2
	RegistryTypeDWORD  = 3
	RegistryTypeQWORD  = 4
)

func MsgNumber(request proto.Message) uint32 {
	switch request.(type) {

	case *Register:
		return MsgRegister
	case *TaskReq:
		return MsgTaskReq
	case *Ping:
		return MsgPing
	case *KillReq:
		return MsgKillSessionReq
	case *LsReq:
		return MsgLsReq
	case *Ls:
		return MsgLs
	case *DownloadReq:
		return MsgDownloadReq
	case *Download:
		return MsgDownload
	case *UploadReq:
		return MsgUploadReq
	case *Upload:
		return MsgUpload
	case *CdReq:
		return MsgCdReq
	case *PwdReq:
		return MsgPwdReq
	case *Pwd:
		return MsgPwd
	case *RmReq:
		return MsgRmReq
	case *Rm:
		return MsgRm
	case *MkdirReq:
		return MsgMkdirReq
	case *Mkdir:
		return MsgMkdir
	case *PsReq:
		return MsgPsReq
	case *Ps:
		return MsgPs
	case *ShellReq:
		return MsgShellReq
	case *Shell:
		return MsgShell
	case *ShellResizeReq:
		return MsgShellResizeReq
	case *ProcessDumpReq:
		return MsgProcessDumpReq
	case *ProcessDump:
		return MsgProcessDump
	case *ImpersonateReq:
		return MsgImpersonateReq
	case *Impersonate:
		return MsgImpersonate
	case *RunAsReq:
		return MsgRunAsReq
	case *RunAs:
		return MsgRunAs
	case *RevToSelfReq:
		return MsgRevToSelfReq
	case *InvokeGetSystemReq:
		return MsgInvokeGetSystemReq
	case *GetSystem:
		return MsgGetSystem
	case *ExecuteAssemblyReq:
		return MsgExecuteAssemblyReq
	case *InvokeExecuteAssemblyReq:
		return MsgInvokeExecuteAssemblyReq
	case *ExecuteAssembly:
		return MsgExecuteAssembly
	case *ExecuteWindowsReq:
		return MsgExecuteWindowsReq
	case *InvokeMigrateReq:
		return MsgInvokeMigrateReq
	case *SideloadReq:
		return MsgSideloadReq
	case *Sideload:
		return MsgSideload
	case *SpawnDllReq:
		return MsgSpawnDllReq
	case *SpawnDll:
		return MsgSpawnDll
	case *IfconfigReq:
		return MsgIfconfigReq
	case *Ifconfig:
		return MsgIfconfig
	case *ExecuteReq:
		return MsgExecuteReq
	case *ExecuteChildrenReq:
		return MsgExecuteChildrenReq
	case *TerminateReq:
		return MsgTerminateReq
	case *Terminate:
		return MsgTerminate
	case *ScreenshotReq:
		return MsgScreenshotReq
	case *Screenshot:
		return MsgScreenshot
	case *NetstatReq:
		return MsgNetstatReq

	case *PivotStartListenerReq:
		return MsgPivotStartListenerReq
	case *PivotStopListenerReq:
		return MsgPivotStopListenerReq
	case *PivotListenersReq:
		return MsgPivotListenersReq
	case *PivotListeners:
		return MsgPivotListeners
	case *PivotPing:
		return MsgPivotPeerPing

	case *StartServiceReq:
		return MsgStartServiceReq
	case *StopServiceReq:
		return MsgStopServiceReq
	case *RemoveServiceReq:
		return MsgRemoveServiceReq
	case *MakeTokenReq:
		return MsgMakeTokenReq
	case *MakeToken:
		return MsgMakeToken
	case *EnvReq:
		return MsgEnvReq
	case *EnvInfo:
		return MsgEnvInfo
	case *SetEnvReq:
		return MsgSetEnvReq
	case *SetEnv:
		return MsgSetEnv
	case *UnsetEnvReq:
		return MsgUnsetEnvReq
	case *RegistryReadReq:
		return MsgRegistryReadReq
	case *RegistryWriteReq:
		return MsgRegistryWriteReq
	case *RegistryCreateKeyReq:
		return MsgRegistryCreateKeyReq
	case *RegistryDeleteKeyReq:
		return MsgRegistryDeleteKeyReq

	case *WGPortForwardStartReq:
		return MsgWGStartPortFwdReq
	case *WGPortForwardStopReq:
		return MsgWGStopPortFwdReq
	case *WGSocksStartReq:
		return MsgWGStartSocksReq
	case *WGSocksStopReq:
		return MsgWGStopSocksReq
	case *WGTCPForwardersReq:
		return MsgWGListForwardersReq
	case *WGSocksServersReq:
		return MsgWGListSocksReq

	case *PortfwdReq:
		return MsgPortfwdReq
	case *Portfwd:
		return MsgPortfwd

	case *ReconfigureReq:
		return MsgReconfigureReq
	case *Reconfigure:
		return MsgReconfigure

	case *SSHCommandReq:
		return MsgSSHCommandReq

	case *GetPrivsReq:
		return MsgGetPrivsReq
	case *RegistrySubKeyListReq:
		return MsgRegistrySubKeysListReq
	case *RegistryListValuesReq:
		return MsgRegistryListValuesReq

	case *RegisterExtensionReq:
		return MsgRegisterExtensionReq
	case *CallExtensionReq:
		return MsgCallExtensionReq
	case *ListExtensionsReq:
		return MsgListExtensionsReq

	case *BeaconTasks:
		return MsgBeaconTasks

	case *OpenSession:
		return MsgOpenSession
	case *CloseSession:
		return MsgCloseSession

	case *MvReq:
		return MsgMvReq
	case *Mv:
		return MsgMv

	case *CpReq:
		return MsgCpReq
	case *Cp:
		return MsgCp

	case *CurrentTokenOwnerReq:
		return MsgCurrentTokenOwnerReq
	case *CurrentTokenOwner:
		return MsgCurrentTokenOwner
	case *InvokeInProcExecuteAssemblyReq:
		return MsgInvokeInProcExecuteAssemblyReq

	case *RportFwdStartListenerReq:
		return MsgRportFwdStartListenerReq
	case *RportFwdStopListenerReq:
		return MsgRportFwdStopListenerReq
	case *RportFwdListenersReq:
		return MsgRportFwdListenersReq
	case *RportFwdListeners:
		return MsgRportFwdListeners
	case *RPortfwdReq:
		return MsgRPortfwdReq

	case *ChmodReq:
		return MsgChmodReq
	case *Chmod:
		return MsgChmod
	case *ChownReq:
		return MsgChownReq
	case *Chown:
		return MsgChown
	case *ChtimesReq:
		return MsgChtimesReq
	case *Chtimes:
		return MsgChtimes

	case *GrepReq:
		return MsgGrepReq

	case *MountReq:
		return MsgMountReq

	case *MemfilesListReq:
		return MsgMemfilesListReq

	case *MemfilesAddReq:
		return MsgMemfilesAddReq
	case *MemfilesAdd:
		return MsgMemfilesAdd
	case *MemfilesRmReq:
		return MsgMemfilesRmReq
	case *MemfilesRm:
		return MsgMemfilesRm

	case *RegisterWasmExtensionReq:
		return MsgRegisterWasmExtensionReq
	case *DeregisterWasmExtensionReq:
		return MsgDeregisterWasmExtensionReq
	case *ListWasmExtensionsReq:
		return MsgListWasmExtensionsReq
	case *ExecWasmExtensionReq:
		return MsgExecWasmExtensionReq

	case *ServicesReq:
		return MsgServicesReq

	case *ServiceDetailReq:
		return MsgServiceDetailReq

	case *StartServiceByNameReq:
		return MsgStartServiceByNameReq

	case *RegistryReadHiveReq:
		return MsgRegistryReadHiveReq
	}
	return uint32(0)
}
