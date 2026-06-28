
package procdump

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)


type MemoryRegion struct {
	start uint64

	end uint64

	isFile bool
	
	fileName string
}

var mapLineModel = regexp.MustCompile(`^(\w+)-(\w+)\s+(\S+)\s+\S+\s+(\S+)\s+\d+\s*(\S+)?$`)

type LinuxDump struct {
	data []byte
}

func (d *LinuxDump) Data() []byte {
	return d.data
}


func parseMap(mapLine string) *MemoryRegion {
	regionInformation := mapLineModel.FindStringSubmatch(mapLine)
	
	if regionInformation == nil {
		return nil
	}

	if strings.HasPrefix(regionInformation[3], "r") {
		
		if regionInformation[5] == "[vvar]" || regionInformation[5] == "[vdso]" || regionInformation[5] == "[vsyscall]" {
			return nil
		}

		memRegion := MemoryRegion{}
		regionStart, err := strconv.ParseUint(regionInformation[1], 16, 64)
		if err != nil {
			return nil
		}
		memRegion.start = regionStart

		regionEnd, err := strconv.ParseUint(regionInformation[2], 16, 64)
		if err != nil {
			return nil
		}
		
		memRegion.end = regionEnd

		if regionInformation[4] == "00:00" {
			memRegion.isFile = false
			memRegion.fileName = ""
		} else {
			memRegion.isFile = true
			memRegion.fileName = regionInformation[5]
		}
		return &memRegion
	}
	
	return nil
}

func createMemoryMap(pid int32) ([]*MemoryRegion, uint64, error) {
	maps, err := os.Open("/proc/" + strconv.FormatInt(int64(pid), 10) + "/maps")

	if err != nil {
		return nil, 0, fmt.Errorf("{{if .Config.Debug}}Could not open memory map for the process{{end}}")
	}

	defer maps.Close()

	var memorySize uint64 = 0
	var completeMemoryMap []*MemoryRegion

	buffer := bufio.NewReader(maps)
	line, err := buffer.ReadString('\n')

	for err == nil {
		memoryMapInfo := parseMap(strings.TrimSpace(line))
		if memoryMapInfo != nil && !memoryMapInfo.isFile {
			completeMemoryMap = append(completeMemoryMap, memoryMapInfo)
			memorySize += memoryMapInfo.end - memoryMapInfo.start
		}
		line, err = buffer.ReadString('\n')
	}

	if err != nil && err != io.EOF {
		return nil, 0, fmt.Errorf("{{if .Config.Debug}}Error encountered reading through memory maps{{end}}")
	}

	return completeMemoryMap, memorySize, nil
}

func checkPermissions() (bool, error) {
	if currentUID := os.Getuid(); currentUID != 0 {
		return false, fmt.Errorf("{{if .Config.Debug}}Must be root to read memory from another process{{end}}")
	}

	ptrace_scope, err := os.ReadFile("/proc/sys/kernel/yama/ptrace_scope")
	if err != nil {
		return true, nil
	}

	if strings.TrimSpace(string(ptrace_scope)) == "3" {
		return false, fmt.Errorf("{{if .Config.Debug}}ptrace_scope is too restrictive{{end}}")
	}
	
	return true, nil
}

func isOldKernelVersion() bool {
	kernelVersionRegex := regexp.MustCompile(`^(\d+)\.(\d+).*$`)

	kernelVersion, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return true
	}

	majorMinorKVer := kernelVersionRegex.FindStringSubmatch(strings.TrimSpace(string(kernelVersion)))

	if majorMinorKVer == nil {
		return true
	}

	majorKVer, err := strconv.Atoi(majorMinorKVer[1])
	if err != nil {
		return true
	}
	
	if majorKVer > 3 {
		return false
	} else if majorKVer == 3 {
		minorKVer, err := strconv.Atoi(majorMinorKVer[2])
		if err != nil {
			return true
		}

		if minorKVer >= 3 {
			return false
		} else {
			return true
		}
	} else {
		return true
	}
}

func dumpProcess(pid int32) (ProcessDump, error) {
	res := &LinuxDump{}

	usePTrace := isOldKernelVersion()

	permissionsOK, err := checkPermissions()
	
	if !permissionsOK || err != nil {
		return res, err
	}

	processRegions, dumpSize, err := createMemoryMap(pid)
	if err != nil {
		return res, err
	}

	res.data = make([]byte, dumpSize)

	currentDumpOffset := 0

	if usePTrace {
		proc, err := os.FindProcess(int(pid))
		if err != nil {
			return res, fmt.Errorf("{{if .Config.Debug}}Could not attach to the process, process does not exist{{end}}")
		}
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		err = syscall.PtraceAttach(int(pid))
		if err != nil {
			return res, fmt.Errorf("{{if .Config.Debug}}Could not attach to the process{{end}}")
		}

		_, err = proc.Wait()
		
		if err != nil {
			return res, fmt.Errorf("{{if .Config.Debug}}Failure in waiting for the process after attaching{{end}}")
		}

		for _, region := range(processRegions) {
			numberOfBytes := int(region.end - region.start)
			bytesRead, err := syscall.PtracePeekData(int(pid), uintptr(region.start), res.data[currentDumpOffset:currentDumpOffset + numberOfBytes])
			if err != nil {
				return res, fmt.Errorf("{{if .Config.Debug}}Error reading process memory{{end}}")
			}
			currentDumpOffset += bytesRead
		}
		
		err = syscall.Kill(int(pid), syscall.SIGCONT)
		if err != nil {
			return res, fmt.Errorf("{{if .Config.Debug}}Sending continue signal failed - the process is likely hung. Recommend killing it.{{end}}")
		}

		err = syscall.PtraceDetach(int(pid))
		if err != nil {
			return res, fmt.Errorf("{{if .Config.Debug}}Could not detach from the process - the process is likely hung. Recommend killing it.{{end}}")
		}
		
	} else {
		processMemory, err := os.Open("/proc/" + strconv.FormatInt(int64(pid), 10) + "/mem")

		if err != nil {
			return res, fmt.Errorf("{{if .Config.Debug}}Could not open process memory{{end}}")
		}

		defer processMemory.Close()

		for _, region := range(processRegions) {
			numberOfBytes := int(region.end - region.start)
			bytesRead, err := processMemory.ReadAt(res.data[currentDumpOffset:currentDumpOffset + numberOfBytes], int64(region.start))
			if err != nil && err != io.EOF {
				return res, fmt.Errorf("{{if .Config.Debug}}Error reading process memory{{end}}")
			}
			currentDumpOffset += bytesRead
		}
	}

	return res, nil
}
