package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/db"
)

func (s *Server) GetOperators(ctx context.Context, _ *commonpb.Empty) (*clientpb.Operators, error) {
	operators := &clientpb.Operators{Operators: []*clientpb.Operator{}}
	dbOperators, err := db.OperatorAll()
	if err != nil {
		return nil, ErrDatabaseFailure
	}
	for _, dbOperator := range dbOperators {
		operators.Operators = append(operators.Operators, &clientpb.Operator{
			Name:   dbOperator.Name,
			Online: isOperatorOnline(dbOperator.Name),
		})
	}
	return operators, nil
}

func isOperatorOnline(commonName string) bool {
	for _, operator := range core.Clients.ActiveOperators() {
		if commonName == operator {
			return true
		}
	}
	return false
}
