//go:build linux

package mount


import (
	"bufio"
	"os"
	"strings"
	"syscall"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func GetMountInformation() ([]*phantompb.MountInfo, error) {
	mountInfo := make([]*phantompb.MountInfo, 0)

	file, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return mountInfo, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		mountRoot := fields[3]
		mountPoint := fields[4]
		mountOptions := fields[5]
		mountType := fields[len(fields)-3]
		mountSource := fields[len(fields)-2]

		var stat syscall.Statfs_t
		err := syscall.Statfs(mountPoint, &stat)
		if err != nil {
			continue
		}

		var mountData phantompb.MountInfo

		mountData.Label = mountRoot
		mountData.MountPoint = mountPoint
		mountData.VolumeType = mountType
		mountData.VolumeName = mountSource
		mountData.MountOptions = mountOptions
		mountData.TotalSpace = stat.Blocks * uint64(stat.Bsize)
		mountInfo = append(mountInfo, &mountData)

	}

	return mountInfo, nil
}
