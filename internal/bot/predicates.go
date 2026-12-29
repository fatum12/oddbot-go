package bot

import (
	"context"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"regexp"
	"strings"
)

var commandRegexp = regexp.MustCompile(`^/([A-Za-zА-ЯЁа-яё0-9_]+)(@\w+)?(?: (.+))?$`)

func commandEqual(command string) th.Predicate {
	return func(_ context.Context, update telego.Update) bool {
		if update.Message == nil {
			return false
		}

		matches := commandRegexp.FindStringSubmatch(update.Message.Text)
		if len(matches) != th.CommandMatchGroupsLen {
			matches = commandRegexp.FindStringSubmatch(update.Message.Caption)
			if len(matches) != th.CommandMatchGroupsLen {
				return false
			}
		}

		return strings.EqualFold(matches[th.CommandMatchCmdGroup], command)
	}
}
