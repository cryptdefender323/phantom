package pivots


import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/rsteube/carapace"
)

func SelectPivotListener(listeners []*phantompb.PivotListener, con *console.PhantomClient) (*phantompb.PivotListener, error) {
	buf := bytes.NewBufferString("")
	table := tabwriter.NewWriter(buf, 0, 2, 2, ' ', 0)
	for _, listener := range listeners {
		fmt.Fprintf(table, "%d\t%s\t%s\t\n", listener.ID, PivotTypeToString(listener.Type), listener.BindAddress)
	}
	table.Flush()
	options := strings.Split(buf.String(), "\n")
	options = options[:len(options)-1]
	if len(options) == 0 {
		return nil, errors.New("no task to select from")
	}

	selected := ""
	err := forms.Select("Select a beacon task:", options, &selected)
	if err != nil {
		return nil, err
	}
	for index, value := range options {
		if value == selected {
			return listeners[index], nil
		}
	}
	return nil, errors.New("task not found")
}

func PivotIDCompleter(con *console.PhantomClient) carapace.Action {
	callback := func(_ carapace.Context) carapace.Action {
		results := make([]string, 0)

		pivotListeners, err := con.Rpc.PivotSessionListeners(context.Background(), &phantompb.PivotListenersReq{
			Request: con.ActiveTarget.Request(con.App.ActiveMenu().Root()),
		})
		if err != nil {
			return carapace.ActionMessage("failed to get remote pivots: %s", err.Error())
		}

		for _, listener := range pivotListeners.Listeners {
			results = append(results, strconv.Itoa(int(listener.ID)))
			results = append(results, fmt.Sprintf("[%s] %s (%d pivots)", listener.Type, listener.BindAddress, len(listener.Pivots)))
		}

		if len(results) == 0 {
			return carapace.ActionMessage("no pivot listeners")
		}

		return carapace.ActionValuesDescribed(results...).Tag("pivot listeners")
	}

	return carapace.ActionCallback(callback)
}
