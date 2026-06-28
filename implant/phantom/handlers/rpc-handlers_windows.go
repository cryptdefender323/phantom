package handlers


import (
	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/ps"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

func psHandler(data []byte, resp RPCResponse) {
	psListReq := &phantompb.PsReq{}
	err := proto.Unmarshal(data, psListReq)
	if err != nil {
		log.Printf("error decoding message: %v", err)
		return
	}
	procs, err := ps.Processes(psListReq.FullInfo)
	if err != nil {
		log.Printf("failed to list procs %v", err)
	}

	psList := &phantompb.Ps{
		Processes: []*commonpb.Process{},
	}

	for _, proc := range procs {
		p := &commonpb.Process{
			Pid:          int32(proc.Pid()),
			Ppid:         int32(proc.PPid()),
			Executable:   proc.Executable(),
			Owner:        proc.Owner(),
			Architecture: proc.Architecture(),
		}
		p.CmdLine = proc.(*ps.WindowsProcess).CmdLine()
		p.SessionID = int32(proc.(*ps.WindowsProcess).SessionID())
		psList.Processes = append(psList.Processes, p)
	}
	data, err = proto.Marshal(psList)
	resp(data, err)
}
