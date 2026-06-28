package registry

import (
	"errors"
	"fmt"
	"math/rand"
	"os"

	"log"
	"strings"

	"github.com/cryptdefender3232/phantom/implant/phantom/priv"
	"github.com/cryptdefender3232/phantom/implant/phantom/syscalls"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var hives = map[string]registry.Key{
	"HKCR": registry.CLASSES_ROOT,
	"HKCU": registry.CURRENT_USER,
	"HKLM": registry.LOCAL_MACHINE,
	"HKPD": registry.PERFORMANCE_DATA,
	"HKU":  registry.USERS,
	"HKCC": registry.CURRENT_CONFIG,
}

func openKey(hostname string, hive string, path string, access uint32) (*registry.Key, error) {
	var (
		key registry.Key
		err error
	)
	hiveKey, found := hives[hive]
	if !found {
		return nil, fmt.Errorf("could not find hive %s", hive)
	}
	localKey, err := registry.OpenKey(hiveKey, path, access)
	if hostname != "" {
		remKey, err := registry.OpenRemoteKey(hostname, hiveKey)
		if err != nil {
			return nil, err
		}
		key, err = registry.OpenKey(remKey, path, access)
	} else {
		key = localKey
	}
	if err != nil {
		return nil, err
	}
	return &key, nil
}

func ReadKey(hostname string, hive string, path string, key string) (string, error) {
	var (
		buf    []byte
		result string
	)

	k, err := openKey(hostname, hive, path, registry.QUERY_VALUE)
	if err != nil {
		log.Printf("could not open key %s: %s\n", path, err.Error())
		return "", err
	}

	_, valType, err := k.GetValue(key, buf)
	if err != nil {
		return "", err
	}
	switch valType {
	case registry.BINARY:
		val, _, err := k.GetBinaryValue(key)
		if err != nil {
			return "", err
		}
		result = fmt.Sprintf("%v", val)
	case registry.SZ:
		fallthrough
	case registry.EXPAND_SZ:
		val, _, err := k.GetStringValue(key)
		if err != nil {
			return "", err
		}
		result = val
	case registry.DWORD:
		fallthrough
	case registry.QWORD:
		val, _, err := k.GetIntegerValue(key)
		if err != nil {
			return "", err
		}
		result = fmt.Sprintf("0x%08x", val)
	case registry.MULTI_SZ:
		val, _, err := k.GetStringsValue(key)
		if err != nil {
			return "", err
		}
		result = strings.Join(val, "\n")
	default:
		return "", fmt.Errorf("unhandled type: %d", valType)
	}
	return result, nil
}

func WriteKey(hostname string, hive string, path string, key string, value interface{}) error {
	k, err := openKey(hostname, hive, path, registry.QUERY_VALUE|registry.SET_VALUE|registry.WRITE)
	if err != nil {
		log.Printf("could not open key %s: %s\n", path, err.Error())
		return err
	}

	switch v := value.(type) {
	case uint32:
		err = k.SetDWordValue(key, v)
	case uint64:
		err = k.SetQWordValue(key, v)
	case string:
		err = k.SetStringValue(key, v)
	case []byte:
		err = k.SetBinaryValue(key, v)
	default:
		return fmt.Errorf("unknow type")
	}

	return err
}

func DeleteKey(hostname string, hive string, path string, key string) error {
	k, err := openKey(hostname, hive, path, registry.SET_VALUE)
	if err != nil {
		log.Printf("could not open key %s: %s\n", path, err.Error())
		return err
	}

	err = k.DeleteValue(key)
	if err != nil {
		err = registry.DeleteKey(*k, key)
	}

	return err
}

func ListSubKeys(hostname string, hive string, path string) (results []string, err error) {
	k, err := openKey(hostname, hive, path, registry.READ|registry.RESOURCE_LIST|registry.FULL_RESOURCE_DESCRIPTOR)
	if err != nil {
		return
	}
	kInfo, err := k.Stat()
	if err != nil {
		return
	}
	return k.ReadSubKeyNames(int(kInfo.SubKeyCount))
}

func ListValues(hostname string, hive string, path string) (results []string, err error) {
	k, err := openKey(hostname, hive, path, registry.READ|registry.RESOURCE_LIST|registry.FULL_RESOURCE_DESCRIPTOR)
	if err != nil {
		return
	}
	kInfo, err := k.Stat()
	if err != nil {
		return
	}
	return k.ReadValueNames(int(kInfo.ValueCount))
}

func CreateSubKey(hostname string, hive string, path string, keyName string) error {
	k, err := openKey(hostname, hive, path, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	_, _, err = registry.CreateKey(*k, keyName, registry.ALL_ACCESS)
	return err
}

func generateTempFileName() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	randomBytes := make([]byte, 8)
	for i := range randomBytes {
		randomBytes[i] = charset[rand.Intn(len(charset))]
	}
	return string(randomBytes) + ".tmp"
}

func ReadHive(requestedRootHive string, requestedHive string) ([]byte, error) {
	err := priv.SePrivEnable("SeBackupPrivilege")
	if err != nil {
		log.Println("SePrivEnable failed:", err)
		return nil, err
	}


	var tempFileName string
	for {
		tempFileName = fmt.Sprintf("%s\\%s", os.TempDir(), generateTempFileName())
		if _, err := os.Stat(tempFileName); errors.Is(err, os.ErrNotExist) {
			log.Printf("Going to output hive data to %s", tempFileName)
			break
		}
	}
	tempFileNamePtr, err := windows.UTF16PtrFromString(tempFileName)
	if err != nil {
		return nil, err
	}

	hiveHandle, err := openKey("", requestedRootHive, requestedHive, registry.READ)

	if err != nil {
		log.Printf("Could not open %s\\%s: %v", requestedRootHive, requestedHive, err)
		return nil, err
	}
	defer hiveHandle.Close()

	err = syscalls.RegSaveKeyW(windows.Handle(*hiveHandle), tempFileNamePtr, nil)
	if err != nil {
		log.Printf("Could not save %s\\%s to %s: %v", requestedRootHive, requestedHive, tempFileName, err)
		return nil, err
	}

	data, err := os.ReadFile(tempFileName)
	if err != nil {
		log.Printf("Could not open temp file: %v", err)
		return nil, err
	}
	err = os.Remove(tempFileName)
	if err != nil {
		log.Printf("Could not delete temp file: %v", err)
		return data, err
	}

	return data, nil
}
