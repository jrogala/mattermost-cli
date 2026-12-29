package tests

import (
	"encoding/json"
	"fmt"

	"github.com/jrogala/mattermost-cli/pkg/ops"
)

func (sc *scenarioCtx) userPostedThenDeleted(username, text, channel string) error {
	token := sc.env.Users[username].Token
	id, err := sc.env.PostMessage(token, sc.channels[channel], text)
	if err != nil {
		return err
	}
	return sc.env.DeletePost(token, id)
}

func (sc *scenarioCtx) aThreadOfReplies(n int, username, root, channel string) error {
	token := sc.env.Users[username].Token
	rootID, err := sc.env.PostMessage(token, sc.channels[channel], root)
	if err != nil {
		return err
	}
	for i := range n {
		data, _, err := sc.env.apiCall("POST", "/posts", map[string]string{
			"channel_id": sc.channels[channel], "root_id": rootID, "message": fmt.Sprintf("reply %d", i),
		}, token)
		if err != nil {
			return err
		}
		var post struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(data, &post); err != nil {
			return err
		}
		sc.lastPostID = post.ID
	}
	return nil
}

func (sc *scenarioCtx) iReadTheThreadOfTheLastReply() error {
	msgs, err := ops.ReadThread(sc.client, sc.lastPostID)
	sc.messages = msgs
	return err
}

func (sc *scenarioCtx) firstMessageIsTheRoot(text string) error {
	msgs, _ := sc.messages.([]ops.Message)
	if len(msgs) == 0 || msgs[0].Text != text || msgs[0].RootID != "" {
		return fmt.Errorf("the first message is not the root %q", text)
	}
	for _, m := range msgs[1:] {
		if m.RootID != msgs[0].ID {
			return fmt.Errorf("message %q has root %q, wanted %q", m.Text, m.RootID, msgs[0].ID)
		}
	}
	return nil
}

func (sc *scenarioCtx) iListMyChannelsActiveSince(since string) error {
	list, err := ops.ListChannels(sc.client, ops.ListOptions{ActiveSince: since})
	sc.channelList = list
	return err
}
