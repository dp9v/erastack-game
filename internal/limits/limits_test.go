package limits

import (
	"testing"
	"time"
)

func TestFromEnv(t *testing.T) {
	env := map[string]string{"ROOM_LIFETIME": "90m", "MAX_CARDS": "20", "RATE_LIMIT_SCALE": "2", "MAX_ROOMS": ""}
	l, err := FromEnv(func(k string) string { return env[k] })
	d := Default()
	if err != nil || l.RoomTTL != 90*time.Minute || l.Cards != 20 || l.Rooms != d.Rooms || l.Rates[Login] != 2*d.Rates[Login] {
		t.Errorf("got %+v %v", l, err)
	}
	for k, v := range map[string]string{"ROOM_LIFETIME": "3", "MAX_CARDS": "-1", "MAX_ZIP_MB": "x"} {
		if _, err := FromEnv(func(n string) string { return map[string]string{k: v}[n] }); err == nil {
			t.Errorf("%s=%s accepted", k, v)
		}
	}
}
