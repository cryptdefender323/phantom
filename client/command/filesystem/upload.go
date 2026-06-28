package filesystem


import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/implant/phantom/handlers/matcher"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/util/encoders"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func determineDirPathFilter(targetPath string) (string, string) {
	filter := ""

	path := ""

	if targetPath != "." {

		testPath := strings.Replace(targetPath, "\\", "/", -1)
		lastSeparatorOccurrence := strings.LastIndex(testPath, "/")

		if lastSeparatorOccurrence == -1 {
			filter = targetPath
			path = "."
		} else {

			path = targetPath[:lastSeparatorOccurrence+1]
			filter = targetPath[lastSeparatorOccurrence+1:]
		}
	} else {
		path = targetPath
	}

	return path, filter
}

func standarizeArchiveFileName(path string, uploadPathSpecified string) string {
	var standardFilePath string = strings.ReplaceAll(path, "\\", "/")
	var standardUploadPath string = strings.ReplaceAll(uploadPathSpecified, "\\", "/")

	if strings.HasPrefix(standardFilePath, "//") {
		return standardFilePath[2:]
	} else {
		beginningOfUploadPath, _, _ := strings.Cut(standardUploadPath, "/")
		if index := strings.Index(standardFilePath, beginningOfUploadPath); index != -1 {
			standardFilePath = "/" + standardFilePath[index:]
		}
		pathParts := strings.SplitN(standardFilePath, "/", 2)
		if len(pathParts) < 2 {
			return standardFilePath
		}

		basePath := pathParts[0]
		fileRelPath := pathParts[1]

		if basePath == "" {
			return fileRelPath
		} else {
			basePath = strings.ReplaceAll(basePath, ":", "")
			basePath = strings.ToLower(basePath)
			return basePath + "/" + fileRelPath
		}
	}
}

func tarDirectory(sourcePath string, pathAsSpecified string, sourceFilter string, recurse bool, preserveDirStructure bool) ([]byte, int, int, error) {
	readFiles := 0
	unreadableFiles := 0
	var matchingFiles []string
	var buffer bytes.Buffer
	tarWriter := tar.NewWriter(&buffer)

	if !recurse {
		testPath := strings.ReplaceAll(sourcePath, "\\", "/")
		directory, err := os.Open(sourcePath)
		if err != nil {
			return nil, readFiles, unreadableFiles, err
		}
		directoryFiles, err := directory.Readdirnames(0)
		directory.Close()
		if err != nil {
			return nil, readFiles, unreadableFiles, err
		}

		for _, fileName := range directoryFiles {
			standardFileName := strings.ReplaceAll(testPath+fileName, "\\", "/")
			if sourceFilter != "" {
				match, err := matcher.Match(sourcePath+sourceFilter, standardFileName)
				if err == nil && match {
					matchingFiles = append(matchingFiles, standardFileName)
				}
			} else {
				matchingFiles = append(matchingFiles, standardFileName)
			}
		}
	} else {
		filepath.WalkDir(sourcePath, func(file string, d os.DirEntry, err error) error {
			filePath := strings.ReplaceAll(file, "\\", "/")
			if sourceFilter != "" {
				testPath := strings.ReplaceAll(filepath.Dir(file), "\\", "/") + "/"
				match, matchErr := matcher.Match(testPath+sourceFilter, filePath)
				if !match || matchErr != nil {
					return nil
				}
				matchingFiles = append(matchingFiles, file)
			} else {
				matchingFiles = append(matchingFiles, file)
			}
			return nil
		})
	}

	var fileName string

	for _, file := range matchingFiles {
		fi, err := os.Stat(file)
		if err != nil {
			unreadableFiles += 1
			continue
		}

		if preserveDirStructure {
			fileName = standarizeArchiveFileName(file, pathAsSpecified)
		} else {
			fileName = fi.Name()
		}

		if fi.Mode()&os.ModeSymlink == os.ModeSymlink {
			file, err = filepath.EvalSymlinks(file)
			if err != nil {
				unreadableFiles += 1
				continue
			}

			fi, err = os.Lstat(file)
			if err != nil {
				unreadableFiles += 1
				continue
			}
		}

		header, err := tar.FileInfoHeader(fi, file)
		if err != nil {
			unreadableFiles += 1
			continue
		}
		header.Name = filepath.ToSlash(fileName)
		if !fi.IsDir() {
			data, err := os.Open(file)
			if err != nil {
				unreadableFiles += 1
				continue
			}
			if err := tarWriter.WriteHeader(header); err != nil {
				unreadableFiles += 1
				data.Close()
				continue
			}
			if _, err := io.Copy(tarWriter, data); err != nil {
				unreadableFiles += 1
				data.Close()
				continue
			}
			data.Close()
			readFiles += 1
		} else {
			if err := tarWriter.WriteHeader(header); err != nil {
				unreadableFiles += 1
				continue
			}
		}
	}

	if err := tarWriter.Close(); err != nil {
		return buffer.Bytes(), readFiles, unreadableFiles, err
	}
	return buffer.Bytes(), readFiles, unreadableFiles, nil
}

func UploadCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	readFiles := 0
	unreadableFiles := 0
	var isDirectory bool
	var fileName string
	var sourceInfomation fs.FileInfo
	var uploadData []byte

	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	remotePath := ""

	localPath := args[0]
	if len(args) > 1 {
		remotePath = args[1]
	}

	recurse, _ := cmd.Flags().GetBool("recurse")
	preserve, _ := cmd.Flags().GetBool("preserve")
	isIOC, _ := cmd.Flags().GetBool("ioc")
	overwrite, _ := cmd.Flags().GetBool("overwrite")

	if localPath == "" {
		con.PrintErrorf("Missing parameter, see `help upload`\n")
		return
	}

	src, _ := filepath.Abs(localPath)

	if remotePath == "" {
		remotePath = fileName
	}

	dst := remotePath

	srcPath, srcFilter := determineDirPathFilter(src)
	sourceInfomation, err := os.Stat(src)

	if err == nil && sourceInfomation.IsDir() {
		if !strings.HasSuffix(src, string(os.PathSeparator)) {
			src += string(os.PathSeparator)
		}
		srcPath = src
		srcFilter = ""
	}

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			sourceInfomation, err = os.Stat(srcPath)
			if errors.Is(err, fs.ErrNotExist) {
				con.PrintErrorf("The source %s does not exist.\n", src)
				return
			} else if errors.Is(err, fs.ErrPermission) {
				con.PrintErrorf("Permissions error when trying to read %s.\n", src)
				return
			}
		}
		if errors.Is(err, fs.ErrPermission) {
			con.PrintErrorf("Permissions error when trying to read %s.\n", src)
			return
		}
	}

	if sourceInfomation == nil {
		con.PrintErrorf("Could not get information about the upload source %s\n", src)
		return
	}

	if sourceInfomation.IsDir() {
		uploadData, readFiles, unreadableFiles, err = tarDirectory(srcPath, localPath, srcFilter, recurse, preserve)
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
		if readFiles == 0 {
			con.PrintErrorf("Could not find any files matching %s\n", src)
			return
		}
		isDirectory = true
		fileName = ""
	} else {
		uploadData, err = os.ReadFile(src)
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
		readFiles = 1
		unreadableFiles = 0
		isDirectory = false
		fileName = filepath.Base(src)
	}

	uploadGzip, _ := new(encoders.Gzip).Encode(uploadData)

	var readFilesQualifier string
	var unsuccessfulFiles string

	if readFiles == 1 {
		readFilesQualifier = ""
	} else {
		readFilesQualifier = "s"
	}

	if unreadableFiles > 0 {
		if unreadableFiles == 1 {
			unsuccessfulFiles = fmt.Sprintf(" (could not read %d file)", unreadableFiles)
		} else {
			unsuccessfulFiles = fmt.Sprintf(" (could not read %d files)", unreadableFiles)
		}
	} else {
		unsuccessfulFiles = ""
	}

	ctrl := make(chan bool)
	con.SpinUntil(fmt.Sprintf("Uploading %d file%s %sfrom %s to %s", readFiles,
		readFilesQualifier,
		unsuccessfulFiles,
		src,
		dst), ctrl)
	upload, err := con.Rpc.Upload(context.Background(), &phantompb.UploadReq{
		Request:     con.ActiveTarget.Request(cmd),
		Path:        dst,
		Data:        uploadGzip,
		Encoder:     "gzip",
		IsIOC:       isIOC,
		FileName:    fileName,
		IsDirectory: isDirectory,
		Overwrite:   overwrite,
	})
	ctrl <- true
	<-ctrl
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if upload.Response != nil && upload.Response.Async {
		con.AddBeaconCallback(upload.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, upload)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintUpload(upload, con)
		})
		con.PrintAsyncResponse(upload.Response)
	} else {
		PrintUpload(upload, con)
	}
}

func PrintUpload(upload *phantompb.Upload, con *console.PhantomClient) {
	if upload.Response != nil && upload.Response.Err != "" {
		con.PrintErrorf("%s\n", upload.Response.Err)
		return
	}
	writtenFileQualifier := "s"
	if upload.WrittenFiles == 1 {
		writtenFileQualifier = ""
	}
	unwrittenFileQualifier := "s"
	if upload.UnwriteableFiles == 1 {
		unwrittenFileQualifier = ""
	}
	if upload.WrittenFiles > 0 {
		if upload.UnwriteableFiles > 0 {
			con.PrintInfof("Wrote %d file%s successfully (%d file%s not written) to %s\n", upload.WrittenFiles, writtenFileQualifier, upload.UnwriteableFiles, unwrittenFileQualifier, upload.Path)
		} else {
			con.PrintInfof("Wrote %d file%s successfully to %s\n", upload.WrittenFiles, writtenFileQualifier, upload.Path)
		}
	} else {
		con.PrintInfof("Could not write %d file%s to %s: the files already exist on the target\n", upload.UnwriteableFiles, unwrittenFileQualifier, upload.Path)
	}
}
