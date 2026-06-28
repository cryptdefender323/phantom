package core


import (
	"errors"
	"sync"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
)

var (
	builders = &sync.Map{}

	ErrDuplicateExternalBuilderName = errors.New("builder name must be unique, this name is already in use")
)

func AddBuilder(builder *clientpb.Builder) error {
	_, loaded := builders.LoadOrStore(builder.Name, builder)
	if loaded {
		return ErrDuplicateExternalBuilderName
	}
	return nil
}

func GetBuilder(builderName string) *clientpb.Builder {
	builder, ok := builders.Load(builderName)
	if !ok {
		return nil
	}
	return builder.(*clientpb.Builder)
}

func AllBuilders() []*clientpb.Builder {
	externalBuilders := []*clientpb.Builder{}
	builders.Range(func(key, value interface{}) bool {
		externalBuilders = append(externalBuilders, value.(*clientpb.Builder))
		return true
	})
	return externalBuilders
}

func RemoveBuilder(builderName string) {
	builders.Delete(builderName)
}
