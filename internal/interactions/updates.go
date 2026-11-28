package interactions

import (
	"bytes"
	"discord-diplomacy/internal/apis/diplomacy"
	"discord-diplomacy/internal/apis/diplomacy/models"
	"discord-diplomacy/internal/types"
	"fmt"
	"sort"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func TurnSummary(notification types.NotificationMessage) ([]*discordgo.MessageSend, error) {
	API := diplomacy.NewAPI()

	g, err := API.GetGame(notification.GameID)
	if err != nil {
		return nil, fmt.Errorf("The game id '%s' is invalid.", notification.GameID)
	}

	board, err := API.GetBoard(g.ID)
	if err != nil {
		return nil, fmt.Errorf("Error getting board: %s", err)
	}

	turn, ok := g.FindTurn(notification.TurnID)
	if !ok {
		return nil, fmt.Errorf("The turn id '%s' is invalid.", notification.TurnID)
	}

	var messages []*discordgo.MessageSend
	var message string
	if g.InProgress {
		groups := make(map[string][]models.CommandValidationResult)
		var players []string
		for _, order := range notification.PreviousTurnOrders {
			if _, exists := groups[order.PlayerName]; !exists {
				players = append(players, order.PlayerName)
			}
			groups[order.PlayerName] = append(groups[order.PlayerName], order)
		}
		sort.Strings(players)
		for i, player := range players {
			content := models.CommandValidationResults(groups[player]).PrettyPrint()
			if i == 0 {
				content = fmt.Sprintf("# %s\n## Previous Turn\n%s", g.Map.Name, content)
			}
			messages = append(messages, &discordgo.MessageSend{Content: content})
		}
		message = fmt.Sprintf("## Next Turn: %s", turn.Name())
		if len(players) == 0 {
			message = fmt.Sprintf("# %s\n%s", g.Map.Name, message)
		}
	} else {
		message = fmt.Sprintf("# %s\n## %s\n%s", g.Map.Name, turn.Name(), g.GameEndSummary())
	}

	messages = append(messages, &discordgo.MessageSend{
		Content: message,
		Files: []*discordgo.File{
			{
				Name:        fmt.Sprintf("diplomacy-%s.png", strings.ReplaceAll(strings.ToLower(turn.Name()), " ", "-")),
				ContentType: "image/png",
				Reader:      bytes.NewReader(board),
			},
		},
	})
	return messages, nil
}
