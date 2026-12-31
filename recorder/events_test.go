package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEvents(t *testing.T) {
	var r response
	if err := json.Unmarshal([]byte(`{"activePlayer":{"summonerName":"Sample"},"allPlayers":[{"summonerName":"Sample","scores":{"creepScore":0,"kills":0,"assists":0,"deaths":1}}],"gameData":{"gameTime":15},"events":{"Events":[{"EventID":0,"EventTime":12,"EventName":"ChampionKill","VictimName":"Sample"},{"EventID":1,"EventTime":13,"EventName":"DragonKill"},{"EventName":"ChampionKill"}]}}`), &r); err != nil {
		t.Fatal(err)
	}
	var m match
	for range 2 {
		m.observe(time.Now(), r)
	}
	if len(m.Events) != 2 || m.Events[0].Role != "victim" || m.Events[1].Name != "DragonKill" || len(m.Gaps) != 1 {
		t.Fatal(m.timeline)
	}
}
