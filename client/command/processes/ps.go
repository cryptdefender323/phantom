package processes


import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"google.golang.org/protobuf/proto"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var knownSecurityTools = map[string]string{
	"ccSvcHst.exe":                    "Symantec Endpoint Protection",
	"cb.exe":                          "Carbon Black",
	"RepMgr.exe":                      "Carbon Black Cloud Sensor",
	"RepUtils.exe":                    "Carbon Black Cloud Sensor",
	"RepUx.exe":                       "Carbon Black Cloud Sensor",
	"RepWSC.exe":                      "Carbon Black Cloud Sensor",
	"scanhost.exe":                    "Carbon Black Cloud Sensor",
	"elastic-agent.exe":               "Elastic Agent",
	"elastic-endpoint.exe":            "Elastic Agent",
	"filebeat.exe":                    "Elastic Agent",
	"metricbeat.exe":                  "Elastic Agent",
	"smartscreen.exe":                 "Windows Smart Screen",
	"MpCmdRun.exe":                    "Windows Defender",
	"MonitoringHost.exe":              "Windows Defender",
	"HealthService.exe":               "Windows Defender",
	"MsMpEng.exe":                     "Windows Defender",
	"NisSrv.exe":                      "Windows Defender",
	"SenseIR.exe":                     "Windows Defender MDE",
	"SenseNdr.exe":                    "Windows Defender MDE",
	"SenseSC.exe":                     "Windows Defender MDE",
	"SenseCE.exe":                     "Windows Defender MDE",
	"SenseCM.exe":                     "Windows Defender MDE",
	"SenseSampleUploader.exe":         "Windows Defender MDE",
	"SenseCncProxy.exe":               "Windows Defender MDE",
	"MsSense.exe":                     "Windows Defender MDE",
	"CSFalconService.exe":             "CrowdStrike",
	"CSFalconContainer.exe":           "CrowdStrike",
	"bdservicehost.exe":               "Bitdefender",
	"bdagent.exe":                     "Bitdefender",
	"bdredline.exe":                   "Bitdefender",
	"Deep Security Manager.exe":       "Trend Micro",
	"coreServiceShell.exe":            "Trend Micro",
	"ds_monitor.exe":                  "Trend Micro",
	"Notifier.exe":                    "Trend Micro",
	"dsa.exe":                         "Trend Micro",
	"ds_nuagent.exe":                  "Trend Micro",
	"coreFrameworkHost.exe":           "Trend Micro",
	"SentinelServiceHost.exe":         "SentinelOne",
	"SentinelStaticEngine.exe":        "SentinelOne",
	"SentinelStaticEngineScanner.exe": "SentinelOne",
	"SentinelAgent.exe":               "SentinelOne",
	"SentinelAgentWorker.exe":         "SentinelOne",
	"SentinelHelperService.exe":       "SentinelOne",
	"SentinelBrowserNativeHost.exe":   "SentinelOne",
	"SentinelUI.exe":                  "SentinelOne",
	"Sysmon.exe":                      "Sysmon",
	"Sysmon64.exe":                    "Sysmon64",
	"CylanceSvc.exe":                  "Cylance",
	"CylanceUI.exe":                   "Cylance",
	"TaniumClient.exe":                "Tanium",
	"TaniumCX.exe":                    "Tanium",
	"TaniumDetectEngine.exe":          "Tanium",
	"collector.exe":                   "Rapid 7 Collector",
	"ir_agent.exe":                    "Rapid 7 Insight Agent",
	"eguiproxy.exe":                   "ESET Security",
	"ekrn.exe":                        "ESET Security",
	"efwd.exe":                        "ESET Security",
	"AmSvc.exe":                       "Cybereason ActiveProbe",
	"CrAmTray.exe":                    "Cybereason ActiveProbe",
	"CrsSvc.exe":                      "Cybereason ActiveProbe",
	"CybereasonAV.exe":                "Cybereason ActiveProbe",
	"cortex-xdr-payload.exe":          "Palo Alto Cortex",
	"cysandbox.exe":                   "Palo Alto Cortex",
	"cyuserservice.exe":               "Palo Alto Cortex",
	"cywscsvc.exe":                    "Palo Alto Cortex",
	"tlaworker.exe":                   "Palo Alto Cortex",
	"AEEngine.exe":                    "Faronics Anti-Executable",
	"Antiexecutable.exe":              "Faronics Anti-Executable",
}

func PsCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	ownerFilter, _ := cmd.Flags().GetString("owner")
	cmdLine, _ := cmd.Flags().GetBool("print-cmdline")
	tree, _ := cmd.Flags().GetBool("tree")
	fullInfo, _ := cmd.Flags().GetBool("full")

	if tree && fullInfo {
		con.PrintWarnf("Process tree and full process metadata were requested. " +
			"Full process metadata is not necessary for the process tree, so the request for full process metadata will be ignored.\n\n")
		fullInfo = false
	}

	if ownerFilter != "" && !fullInfo {
		con.PrintErrorf("Filtering on process owner was requested, but full process metadata was not requested. Re-run the command, and specify the -f flag.\n")
		return
	}

	if cmdLine && !fullInfo {
		con.PrintErrorf("Process command line arguments were requested, but full process metadata was not requested. Re-run the command, and specify the -f flag.\n")
		return
	}

	os := getOS(session, beacon)

	ps, err := con.Rpc.Ps(context.Background(), &phantompb.PsReq{
		FullInfo: fullInfo,
		Request:  con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	if ps.Response != nil && ps.Response.Async {
		con.AddBeaconCallback(ps.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, ps)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintPS(os, ps, false, fullInfo, cmd.Flags(), con)
			products := findKnownSecurityProducts(ps)
			if 0 < len(products) {
				con.Println()
				con.PrintWarnf("Security Product(s): %s\n", strings.Join(products, ", "))
			}
		})
		con.PrintAsyncResponse(ps.Response)
	} else {
		PrintPS(os, ps, true, fullInfo, cmd.Flags(), con)
		products := findKnownSecurityProducts(ps)
		if 0 < len(products) {
			con.Println()
			con.PrintWarnf("Security Product(s): %s\n", strings.Join(products, ", "))
		}
	}
}

func getOS(session *clientpb.Session, beacon *clientpb.Beacon) string {
	if session != nil {
		return session.OS
	} else if beacon != nil {
		return beacon.OS
	}
	return ""
}

func PrintPS(os string, ps *phantompb.Ps, interactive bool, fullInfo bool, flags *pflag.FlagSet, con *console.PhantomClient) {
	pidFilter, _ := flags.GetInt("pid")
	exeFilter, _ := flags.GetString("exe")
	ownerFilter, _ := flags.GetString("owner")
	overflow, _ := flags.GetBool("overflow")
	skipPages, _ := flags.GetInt("skip-pages")
	pstree, _ := flags.GetBool("tree")

	if pstree {
		var currentPID int32
		session, beacon := con.ActiveTarget.GetInteractive()
		if session != nil && session.PID != 0 {
			currentPID = session.PID
		} else if beacon != nil && beacon.PID != 0 {
			currentPID = beacon.PID
		}
		sorted := SortProcessesByPID(ps.Processes)
		tree := NewPsTree(currentPID)
		for _, p := range sorted {
			tree.AddProcess(p)
		}
		con.PrintInfof("Process Tree:\n%s", tree.String())
		return
	}

	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))

	defaultInfo := table.Row{"pid", "ppid", "executable"}

	switch os {
	case "windows":
		if fullInfo {
			tw.AppendHeader(table.Row{"pid", "ppid", "owner", "arch", "executable", "session"})
		} else {
			tw.AppendHeader(defaultInfo)
		}
	case "darwin":
		fallthrough
	case "linux":
		fallthrough
	default:
		if fullInfo {
			tw.AppendHeader(table.Row{"pid", "ppid", "owner", "arch", "executable"})
		} else {
			tw.AppendHeader(defaultInfo)
		}
	}

	cmdLine, _ := flags.GetBool("print-cmdline")
	for _, proc := range ps.Processes {
		if pidFilter != -1 && proc.Pid != int32(pidFilter) {
			continue
		}
		if exeFilter != "" && !strings.Contains(strings.ToLower(proc.Executable), strings.ToLower(exeFilter)) {
			continue
		}
		if ownerFilter != "" && !strings.Contains(strings.ToLower(proc.Owner), strings.ToLower(ownerFilter)) {
			continue
		}
		row := procRow(proc, cmdLine, fullInfo, con)
		tw.AppendRow(row)
	}
	tw.SortBy([]table.SortBy{
		{Name: "pid", Mode: table.AscNumeric},
		{Name: "ppid", Mode: table.AscNumeric},
	})
	if !interactive {
		overflow = true
	}
	settings.PaginateTable(tw, skipPages, overflow, interactive, con)
}

func findKnownSecurityProducts(ps *phantompb.Ps) []string {
	uniqProducts := map[string]struct{}{}
	for _, proc := range ps.Processes {
		if product, ok := knownSecurityTools[proc.Executable]; ok {
			uniqProducts[product] = struct{}{}
		}
	}
	products := make([]string, 0, len(uniqProducts))
	for name := range uniqProducts {
		products = append(products, name)
	}
	return products
}

func procRow(proc *commonpb.Process, cmdLine bool, fullInfo bool, con *console.PhantomClient) table.Row {
	session, beacon := con.ActiveTarget.GetInteractive()

	style := console.StyleNormal
	if _, ok := knownSecurityTools[proc.Executable]; ok {
		style = console.StyleRed
	}
	if session != nil && proc.Pid == session.PID {
		style = console.StyleGreen
	}
	if beacon != nil && proc.Pid == beacon.PID {
		style = console.StyleGreen
	}

	var row table.Row
	switch session.GetOS() {
	case "windows":
		if cmdLine && fullInfo {
			var args string
			if len(proc.CmdLine) >= 1 {
				args = strings.Join(proc.CmdLine, " ")
			} else {
				args = proc.Executable
			}
			row = table.Row{
				style.Render(fmt.Sprintf("%d", proc.Pid)),
				style.Render(fmt.Sprintf("%d", proc.Ppid)),
				style.Render(proc.Owner),
				style.Render(proc.Architecture),
				style.Render(args),
				style.Render(fmt.Sprintf("%d", proc.SessionID)),
			}
		} else {
			if fullInfo {
				row = table.Row{
					style.Render(fmt.Sprintf("%d", proc.Pid)),
					style.Render(fmt.Sprintf("%d", proc.Ppid)),
					style.Render(proc.Owner),
					style.Render(proc.Architecture),
					style.Render(proc.Executable),
					style.Render(fmt.Sprintf("%d", proc.SessionID)),
				}
			} else {
				row = table.Row{
					style.Render(fmt.Sprintf("%d", proc.Pid)),
					style.Render(fmt.Sprintf("%d", proc.Ppid)),
					style.Render(proc.Executable),
				}
			}
		}
	case "darwin":
		fallthrough
	case "linux":
		fallthrough
	default:
		if cmdLine && fullInfo {
			var args string
			if len(proc.CmdLine) >= 2 {
				args = strings.Join(proc.CmdLine, " ")
			} else {
				args = proc.Executable
			}
			row = table.Row{
				style.Render(fmt.Sprintf("%d", proc.Pid)),
				style.Render(fmt.Sprintf("%d", proc.Ppid)),
				style.Render(proc.Owner),
				style.Render(proc.Architecture),
				style.Render(args),
			}
		} else {
			if fullInfo {
				row = table.Row{
					style.Render(fmt.Sprintf("%d", proc.Pid)),
					style.Render(fmt.Sprintf("%d", proc.Ppid)),
					style.Render(proc.Owner),
					style.Render(proc.Architecture),
					style.Render(proc.Executable),
				}
			} else {
				row = table.Row{
					style.Render(fmt.Sprintf("%d", proc.Pid)),
					style.Render(fmt.Sprintf("%d", proc.Ppid)),
					style.Render(proc.Executable),
				}
			}
		}
	}
	return row
}

func GetPIDByName(cmd *cobra.Command, name string, con *console.PhantomClient) int {
	ps, err := con.Rpc.Ps(context.Background(), &phantompb.PsReq{
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		return -1
	}
	for _, proc := range ps.Processes {
		if proc.Executable == name {
			return int(proc.Pid)
		}
	}
	return -1
}

func SortProcessesByPID(ps []*commonpb.Process) []*commonpb.Process {
	sort.Slice(ps, func(i, j int) bool {
		return ps[i].Pid < ps[j].Pid
	})
	return ps
}
