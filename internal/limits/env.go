package limits

import (
	"fmt"
	"strconv"
	"time"
)

// FromEnv applies the overrides documented in .env.example. Unset and empty
// variables keep the default.
func FromEnv(getenv func(string) string) (Limits, error) {
	l := Default()
	var err error
	number := func(name string, min int64, set func(int64)) {
		v := getenv(name)
		if v == "" || err != nil {
			return
		}
		n, e := strconv.ParseInt(v, 10, 32)
		if e != nil || n < min {
			err = fmt.Errorf("%s must be a whole number of at least %d", name, min)
			return
		}
		set(n)
	}
	duration := func(name string, to *time.Duration) {
		v := getenv(name)
		if v == "" || err != nil {
			return
		}
		d, e := time.ParseDuration(v)
		if e != nil || d <= 0 {
			err = fmt.Errorf("%s must be a duration such as 3h or 90m", name)
			return
		}
		*to = d
	}
	number("MAX_ZIP_MB", 1, func(n int64) { l.ZipBytes = n << 20 })
	number("MAX_UNPACKED_MB", 1, func(n int64) { l.UnpackedBytes = n << 20 })
	number("MAX_IMAGE_MB", 1, func(n int64) { l.ImageBytes = n << 20 })
	number("MAX_CARDS", 3, func(n int64) { l.Cards = int(n) })
	number("MAX_PRIVATE_SETS", 1, func(n int64) { l.PrivateSets = int(n) })
	number("MAX_UPLOAD_DISK_MB", 1, func(n int64) { l.UploadDisk = n << 20 })
	number("MAX_ROOMS", 1, func(n int64) { l.Rooms = int(n) })
	number("MAX_ROOMS_PER_IP", 1, func(n int64) { l.RoomsPerIP = int(n) })
	number("RATE_LIMIT_SCALE", 1, func(n int64) {
		for k := range l.Rates {
			l.Rates[k] *= int(n)
		}
	})
	duration("ROOM_LIFETIME", &l.RoomTTL)
	duration("PRIVATE_SET_LIFETIME", &l.PrivateSetTTL)
	return l, err
}
