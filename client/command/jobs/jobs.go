package jobs


import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func JobsCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	if pid, _ := cmd.Flags().GetInt32("kill"); pid != -1 {
		jobKill(uint32(pid), con)
	} else if all, _ := cmd.Flags().GetBool("kill-all"); all {
		killAllJobs(con)
	} else {
		jobs, err := con.Rpc.GetJobs(context.Background(), &commonpb.Empty{})
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
		activeJobs := map[uint32]*clientpb.Job{}
		for _, job := range jobs.Active {
			activeJobs[job.ID] = job
		}
		if 0 < len(activeJobs) {
			PrintJobs(activeJobs, con)
		} else {
			con.PrintInfof("No active jobs\n")
		}
	}
}

func PrintJobs(jobs map[uint32]*clientpb.Job, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"ID",
		"Name",
		"Protocol",
		"Port",
		"Domains",
	})

	var keys []int
	for _, job := range jobs {
		keys = append(keys, int(job.ID))
	}
	sort.Ints(keys)

	for _, k := range keys {
		job := jobs[uint32(k)]
		tw.AppendRow(table.Row{
			fmt.Sprintf("%d", job.ID),
			job.Name,
			job.Protocol,
			fmt.Sprintf("%d", job.Port),
			strings.Join(job.Domains, ","),
		})
	}
	con.Printf("%s\n", tw.Render())
}

func JobsIDCompleter(con *console.PhantomClient) carapace.Action {
	callback := func(_ carapace.Context) carapace.Action {
		jobs, err := con.Rpc.GetJobs(context.Background(), &commonpb.Empty{})
		if err != nil {
			return carapace.ActionMessage("No active jobs")
		}

		results := make([]string, 0)

		for _, job := range jobs.Active {
			results = append(results, strconv.Itoa(int(job.ID)))
			desc := fmt.Sprintf("%s  %s %d", job.Protocol, strings.Join(job.Domains, ","), job.Port)
			results = append(results, desc)
		}

		return carapace.ActionValuesDescribed(results...).Tag("jobs")
	}

	return carapace.ActionCallback(callback)
}

func jobKill(jobID uint32, con *console.PhantomClient) {
	con.PrintInfof("Killing job #%d ...\n", jobID)
	jobKill, err := con.Rpc.KillJob(context.Background(), &clientpb.KillJobReq{
		ID: jobID,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
	} else {
		con.PrintInfof("Successfully killed job #%d\n", jobKill.ID)
	}
}

func killAllJobs(con *console.PhantomClient) {
	jobs, err := con.Rpc.GetJobs(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	for _, job := range jobs.Active {
		jobKill(job.ID, con)
	}
}
