package handlers


import (
	"log"

	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"

	"github.com/cryptdefender3232/phantom/implant/phantom/ps"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"

	"golang.org/x/sys/unix"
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
		p.CmdLine = proc.(*ps.UnixProcess).CmdLine()
		psList.Processes = append(psList.Processes, p)
	}
	data, err = proto.Marshal(psList)
	resp(data, err)
}

func getFdFromPath(path string) (int, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	return fd, nil
}

func getUniqueFd(fd int) string {
	var s unix.Stat_t

	err := unix.Fstat(fd, &s)

	if err != nil {
		return "Unknown"
	}

	return fmt.Sprintf("NS(%d:%d)", s.Dev, s.Ino)
}

func ifconfigLinuxHandler(_ []byte, resp RPCResponse) {
	interfaces := ifconfigLinux()
	log.Printf("network interfaces: %#v", interfaces)
	data, err := proto.Marshal(interfaces)
	resp(data, err)
}

func nsLinuxIfconfig(interfaces *phantompb.Ifconfig) {
	namespacesFound := make(map[uint64]string)

	procDir := "/proc"
	procContents, err := os.ReadDir(procDir)

	if err != nil {
		log.Printf("error reading /proc: %v", err)
		return
	}

	for _, entry := range procContents {
		if !entry.IsDir() {
			continue
		}
		match, _ := filepath.Match("[1-9]*", entry.Name())
		if match {
			checkPath := filepath.Join(procDir, entry.Name(), "/ns/net")

			if _, err := os.Stat(checkPath); !os.IsNotExist(err) {
				var inode uint64

				fileinfo, err := os.Stat(checkPath)

				if err != nil {
					log.Printf("error : %v", err)
					continue
				}
				inode = fileinfo.Sys().(*syscall.Stat_t).Ino
				namespacesFound[inode] = checkPath
			}

		}
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pidPath := strconv.Itoa(os.Getpid())
	tidPath := strconv.Itoa(unix.Gettid())
	origns, _ := getFdFromPath(filepath.Join(procDir, pidPath, "/task", tidPath, "/ns/net"))
	defer unix.Close(origns)

	for _, nsPath := range namespacesFound {
		nsFd, err := unix.Open(nsPath, unix.O_RDONLY|unix.O_CLOEXEC, 0)
		if err != nil {
			continue
		}
		if getUniqueFd(nsFd) == getUniqueFd(origns) {
			continue
		}

		err = unix.Setns(nsFd, unix.CLONE_NEWNET)

		if err != nil {
			continue
		}

		ifaces, _ := net.Interfaces()
		log.Printf("Interfaces: %v\n", ifaces)
		ifconfigParseInterfaces(ifaces, interfaces, nsPath)
	}
	unix.Setns(origns, unix.CLONE_NEWNET)
}

func ifconfigLinux() *phantompb.Ifconfig {
	netInterfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	interfaces := &phantompb.Ifconfig{
		NetInterfaces: []*phantompb.NetInterface{},
	}

	ifconfigParseInterfaces(netInterfaces, interfaces)
	nsLinuxIfconfig(interfaces)

	return interfaces
}

func ifconfigParseInterfaces(netInterfaces []net.Interface, interfaces *phantompb.Ifconfig, namespacePath ...string) {
	var appendNsId = ""
	if len(namespacePath) > 0 {
		appendNsId = fmt.Sprintf(" NS(%v)", namespacePath[0])
	}

	for _, iface := range netInterfaces {
		netIface := &phantompb.NetInterface{
			Index: int32(iface.Index),
			Name:  iface.Name + appendNsId,
		}
		if iface.HardwareAddr != nil {
			netIface.MAC = iface.HardwareAddr.String()
		}
		addresses, err := iface.Addrs()
		if err == nil {
			for _, address := range addresses {
				netIface.IPAddresses = append(netIface.IPAddresses, address.String())
			}
		}
		interfaces.NetInterfaces = append(interfaces.NetInterfaces, netIface)
	}
}
