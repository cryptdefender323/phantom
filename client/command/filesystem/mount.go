
package filesystem

import (
	"context"
	"fmt"
	"math"

	"google.golang.org/protobuf/proto"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var driveTypeMap = map[string]string{
	"0": "Unknown",
	"1": "Root Path invalid (no volume mounted for path)",
	"2": "Removable",
	"3": "Fixed disk",
	"4": "Remote / network drive",
	"5": "CD-ROM",
	"6": "RAM disk",
}

func MountCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}
	mount, err := con.Rpc.Mount(context.Background(), &phantompb.MountReq{
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	os := getOS(session, beacon)
	if mount.Response != nil && mount.Response.Async {
		con.AddBeaconCallback(mount.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, mount)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintMount(os, mount, con)
		})
		con.PrintAsyncResponse(mount.Response)
	} else {
		PrintMount(os, mount, con)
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

func reduceSpaceMetric(numberOfBytes float64) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}

	if numberOfBytes < 1 {
		return fmt.Sprintf("0 %s", units[0])
	}

	base := 1024.0

	exp := math.Floor(math.Log(numberOfBytes) / math.Log(base))
	index := int(math.Min(exp, float64(len(units)-1)))
	divisor := math.Pow(base, float64(index))

	value := numberOfBytes / divisor

	return fmt.Sprintf("%.2f %s", value, units[index])
}

func PrintMount(os string, mount *phantompb.Mount, con *console.PhantomClient) {
	if mount.Response != nil && mount.Response.Err != "" {
		con.PrintErrorf("%s\n", mount.Response.Err)
		return
	}
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))

	switch os {
	case "windows":
		tw.AppendHeader(table.Row{"Volume", "Volume Type", "Mount Point", "Label", "Filesystem", "Used Space", "Free Space", "Total Space"})
	case "darwin":
		fallthrough
	case "linux":
		fallthrough
	default:
		tw.AppendHeader(table.Row{"Source", "Mount Point", "Mount Root", "Filesystem Type", "Options", "Total Space"})
	}

	for _, mountPoint := range mount.Info {
		row := mountRow(os, mountPoint)
		tw.AppendRow(row)
	}

	settings.PaginateTable(tw, 0, false, false, con)
}

func mountRow(os string, mountInfo *phantompb.MountInfo) table.Row {
	var row table.Row

	switch os {
	case "windows":
		volType, ok := driveTypeMap[mountInfo.VolumeType]
		if !ok {
			volType = driveTypeMap["0"]
		}
		row = table.Row{mountInfo.VolumeName,
			volType,
			mountInfo.MountPoint,
			mountInfo.Label,
			mountInfo.FileSystem,
			reduceSpaceMetric(float64(mountInfo.UsedSpace)),
			reduceSpaceMetric(float64(mountInfo.FreeSpace)),
			reduceSpaceMetric(float64(mountInfo.TotalSpace)),
		}
	case "darwin":
		fallthrough
	case "linux":
		fallthrough
	default:
		row = table.Row{mountInfo.VolumeName,
			mountInfo.MountPoint,
			mountInfo.Label,
			mountInfo.VolumeType,
			mountInfo.MountOptions,
			reduceSpaceMetric(float64(mountInfo.TotalSpace)),
		}
	}
	return row
}
