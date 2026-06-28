package reaction


import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/rsteube/carapace"
)

const (
	ReactionFileName = "reactions.json"
)

func GetReactionFilePath() string {
	return path.Join(assets.GetRootAppDir(), ReactionFileName)
}

func SaveReactions(reactions []core.Reaction) error {
	reactionFilePath := GetReactionFilePath()
	data, err := json.MarshalIndent(reactions, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(reactionFilePath, data, 0o600)
}

func LoadReactions() (int, error) {
	reactionFilePath := GetReactionFilePath()
	data, err := os.ReadFile(reactionFilePath)
	if err != nil {
		return 0, err
	}
	reactions := []core.Reaction{}
	err = json.Unmarshal(data, &reactions)
	if err != nil {
		return 0, err
	}
	for _, oldReaction := range core.Reactions.All() {
		core.Reactions.Remove(oldReaction.ID)
	}
	for _, reaction := range reactions {
		if !isReactable(reaction) {
			continue
		}
		core.Reactions.Add(reaction)
	}
	return len(reactions), nil
}

func isReactable(reaction core.Reaction) bool {
	for _, eventType := range core.ReactableEvents {
		if reaction.EventType == eventType {
			return true
		}
	}
	return false
}

func ReactionIDCompleter(_ *console.PhantomClient) carapace.Action {
	results := make([]string, 0)

	for _, reaction := range core.Reactions.All() {
		results = append(results, strconv.Itoa(reaction.ID))
		results = append(results, fmt.Sprintf("[%s] %s", reaction.EventType, strings.Join(reaction.Commands, ",")))
	}

	if len(results) == 0 {
		return carapace.ActionMessage("no reactions available")
	}

	return carapace.ActionValuesDescribed(results...).Tag("reactions")
}
