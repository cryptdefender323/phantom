package generate


import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/util"
	"github.com/gofrs/uuid"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"google.golang.org/protobuf/proto"
)

func TrafficEncodersCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	grpcCtx, cancel := con.GrpcContext(cmd)
	defer cancel()
	encoderMap, err := con.Rpc.TrafficEncoderMap(grpcCtx, &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s", err)
		return
	}
	DisplayTrafficEncoders(encoderMap, con)
}

func DisplayTrafficEncoders(encoderMap *clientpb.TrafficEncoderMap, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"ID",
		"Name",
		"Size (Uncompressed)",
	})
	tw.SortBy([]table.SortBy{
		{Name: "Name", Mode: table.Asc},
	})
	allIDs := []uint64{}
	for _, encoder := range encoderMap.Encoders {
		isDuplicate := util.Contains(allIDs, encoder.ID)
		allIDs = append(allIDs, encoder.ID)
		name := encoder.Wasm.Name
		if isDuplicate {
			name = console.StyleBoldRed.Render(fmt.Sprintf("%s (duplicate id)", name))
		}
		tw.AppendRow(table.Row{
			encoder.ID,
			name,
			util.ByteCountBinary(int64(len(encoder.Wasm.Data))),
		})
	}
	con.Println(tw.Render())
}

func TrafficEncodersAddCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	grpcCtx, cancel := con.GrpcContext(cmd)
	defer cancel()

	data, err := os.ReadFile(args[0])
	if err != nil {
		con.PrintErrorf("%s", err)
		return
	}

	skipTests, _ := cmd.Flags().GetBool("skip-tests")
	testID := uuid.Must(uuid.NewV4()).String()
	trafficEncoder := &clientpb.TrafficEncoder{
		Wasm: &commonpb.File{
			Name: filepath.Base(args[0]),
			Data: data,
		},
		SkipTests: skipTests,
		TestID:    testID,
	}

	completed := make(chan interface{})
	go func() {
		displayTrafficEncoderTestProgress(testID, completed, con)
	}()

	tests, err := con.Rpc.TrafficEncoderAdd(grpcCtx, trafficEncoder)
	completed <- nil
	<-completed
	close(completed)
	if err != nil {
		con.PrintErrorf("Failed to add traffic encoder %s", err)
		con.Println()
		return
	}
	displayTrafficEncoderTests(false, tests, con)
	con.Println()
	if !allTestsPassed(tests) {
		con.Println()
		con.PrintErrorf("%s failed tests!\n", trafficEncoder.Wasm.Name)
		return
	} else {
		for _, test := range tests.Tests {
			if !test.Success && test.Sample != nil {
				saveFailedSample(trafficEncoder.Wasm.Name, test)
			}
		}
	}
	con.Println()
	con.PrintInfof("Successfully added traffic encoder: %s\n", trafficEncoder.Wasm.Name)
}

func saveFailedSample(encoderName string, test *clientpb.TrafficEncoderTest) {
	confirm := false
	_ = forms.Confirm(fmt.Sprintf("Failed to add traffic encoder %s, save failed sample to disk?", encoderName), &confirm)
	if !confirm {
		return
	}
	sampleFileName := fmt.Sprintf("sample-failed_%s_%s.bin", time.Now().Format("2006-01-02-15-04-05"), filepath.Base(encoderName))
	err := os.WriteFile(sampleFileName, test.Sample, 0o644)
	if err != nil {
		fmt.Printf("Failed to save failed sample to disk: %s", err)
		return
	}
}

func allTestsPassed(tests *clientpb.TrafficEncoderTests) bool {
	for _, test := range tests.Tests {
		if !test.Success {
			return false
		}
	}
	return true
}

func displayTrafficEncoderTestProgress(testID string, completed chan interface{}, con *console.PhantomClient) {
	listenerID, events := con.CreateEventListener()
	defer con.RemoveEventListener(listenerID)
	lineCount := 0
	for {
		select {
		case event := <-events:
			if event.EventType == consts.TrafficEncoderTestProgressEvent {
				tests := &clientpb.TrafficEncoderTests{}
				proto.Unmarshal(event.Data, tests)
				if tests.Encoder.TestID != testID {
					continue
				}
				clearLines(lineCount-1, con)
				lineCount = displayTrafficEncoderTests(true, tests, con)
			}
		case <-completed:
			clearLines(lineCount-1, con)
			completed <- nil
			return
		}
	}
}

func clearLines(count int, con *console.PhantomClient) {
	for i := 0; i < count; i++ {
		con.Printf(console.Clearln + "\r")
		con.Printf(console.UpN, 1)
	}
}

func displayTrafficEncoderTests(running bool, tests *clientpb.TrafficEncoderTests, con *console.PhantomClient) int {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Test",
		"Result",
		"Duration",
		"Error",
	})
	tw.SortBy([]table.SortBy{
		{Name: "Test", Mode: table.Asc},
	})
	titleCase := cases.Title(language.AmericanEnglish)
	for _, test := range tests.Tests {
		var success string
		if test.Success {
			success = console.StyleBoldGreen.Render("Passed")
		} else {
			success = console.StyleBoldRed.Render("Failed!")
		}
		errorMsg := "N/A"
		if test.Err != "" {
			errorMsg = titleCase.String(test.Err)
		}
		tw.AppendRow(table.Row{
			test.Name,
			success,
			time.Duration(test.Duration),
			errorMsg,
		})
	}
	tableText := tw.Render()
	con.Printf(console.Clearln+"\r%s\r", tableText)
	lineCount := len(strings.Split(tableText, "\n"))

	if running {
		con.Println()
		con.Println()
		con.Printf("%s\r", console.StyleBold.Render(fmt.Sprintf("  >>> Running test %d of %d please wait ...", len(tests.Tests), tests.TotalTests)))
		lineCount += 2
	}

	return lineCount
}

func TrafficEncodersRemoveCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	_, cancel := con.GrpcContext(cmd)
	defer cancel()

	var name string
	if len(args) > 0 {
		name = args[0]
	}
	if name == "" {
		name = SelectTrafficEncoder(con)
	}
	grpcCtx, cancel := con.GrpcContext(cmd)
	defer cancel()
	_, err := con.Rpc.TrafficEncoderRm(grpcCtx, &clientpb.TrafficEncoder{
		Wasm: &commonpb.File{
			Name: name,
		},
	})
	if err != nil {
		con.PrintErrorf("%s", err)
		return
	}
	con.Println()
	con.PrintInfof("Successfully removed traffic encoder: %s\n", name)
}

func SelectTrafficEncoder(con *console.PhantomClient) string {
	grpcCtx, cancel := con.GrpcContext(nil)
	defer cancel()
	encoders, err := con.Rpc.TrafficEncoderMap(grpcCtx, &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s", err)
		return ""
	}
	var encoderNames []string
	for _, encoder := range encoders.Encoders {
		encoderNames = append(encoderNames, encoder.Wasm.Name)
	}
	sort.Strings(encoderNames)
	var selectedEncoder string
	err = forms.Select("Select a traffic encoder:", encoderNames, &selectedEncoder)
	if err != nil {
		con.PrintErrorf("%s", err)
		return ""
	}
	return selectedEncoder
}
