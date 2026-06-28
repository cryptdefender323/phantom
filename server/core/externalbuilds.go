package core


import "sync"

var (
	externalBuildAssignments = &sync.Map{}
)

type ExternalBuildAssignment struct {
	BuildID      string
	BuilderName  string
	OperatorName string
}

func TrackExternalBuildAssignment(buildID string, builderName string, operatorName string) {
	externalBuildAssignments.Store(buildID, &ExternalBuildAssignment{
		BuildID:      buildID,
		BuilderName:  builderName,
		OperatorName: operatorName,
	})
}

func GetExternalBuildAssignment(buildID string) *ExternalBuildAssignment {
	assignment, ok := externalBuildAssignments.Load(buildID)
	if !ok {
		return nil
	}
	return assignment.(*ExternalBuildAssignment)
}

func RemoveExternalBuildAssignment(buildID string) {
	externalBuildAssignments.Delete(buildID)
}
