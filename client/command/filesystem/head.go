package filesystem


import (
	"context"
	"fmt"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func HeadCmd(cmd *cobra.Command, con *console.PhantomClient, args []string, head bool) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	var filePath string
	var fetchBytes bool
	var fetchSize int64
	var operationName string
	var download *phantompb.Download
	var err error

	if len(args) > 0 {
		filePath = args[0]
	}
	if filePath == "" {
		con.PrintErrorf("Missing parameter: file name\n")
		return
	}

	if cmd.Flags().Changed("bytes") {
		fetchBytes = true
		fetchSize, _ = cmd.Flags().GetInt64("bytes")
		if fetchSize < 0 {
			con.PrintErrorf("The number of bytes specified must be positive.")
			return
		}
		if fetchSize == 1 {
			operationName = "byte"
		} else {
			operationName = "bytes"
		}
	} else {
		fetchBytes = false
		fetchSize, _ = cmd.Flags().GetInt64("lines")
		if fetchSize < 0 {
			con.PrintErrorf("The number of lines specified must be positive.")
			return
		}
		if fetchSize == 1 {
			operationName = "line"
		} else {
			operationName = "lines"
		}
	}

	ctrl := make(chan bool)
	con.SpinUntil(fmt.Sprintf("Retrieving %d %s from %s ...", fetchSize, operationName, filePath), ctrl)

	if !head {
		fetchSize *= -1
	}

	if fetchBytes {
		download, err = con.Rpc.Download(context.Background(), &phantompb.DownloadReq{
			Request:          con.ActiveTarget.Request(cmd),
			Path:             filePath,
			MaxBytes:         fetchSize,
			RestrictedToFile: true,
		})
	} else {
		download, err = con.Rpc.Download(context.Background(), &phantompb.DownloadReq{
			Request:          con.ActiveTarget.Request(cmd),
			Path:             filePath,
			MaxLines:         fetchSize,
			RestrictedToFile: true,
		})
	}

	ctrl <- true
	<-ctrl
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if download.Response != nil && download.Response.Async {
		con.AddBeaconCallback(download.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, download)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintCat(filePath, download, cmd, con)
		})
		con.PrintAsyncResponse(download.Response)
	} else {
		PrintCat(filePath, download, cmd, con)
	}
}
