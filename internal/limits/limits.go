// Package limits keeps every limit in one place, so that they can later differ
// per account.
package limits

import "time"

type Limits struct {
	// Card sets
	ZipBytes      int64
	UnpackedBytes int64
	ImageBytes    int64
	Cards         int
	PrivateSets   int   // saved and not public, per account; the administrator has no limit
	UploadDisk    int64 // total for all stored images

	// Rooms
	RoomTTL       time.Duration
	RoomExtension time.Duration
	Rooms         int
	RoomsPerIP    int
	Players       int
	HostAway      time.Duration // before control passes to another player
	Viewers       int
	CardsPerHand  int

	// PrivateSetTTL replaces the 6 calendar months when it is not 0.
	PrivateSetTTL time.Duration

	// Requests per IP address and hour, by action
	Rates map[Action]int
}

type Action string

const (
	CreateRoom Action = "create_room"
	Upload     Action = "upload"
	Register   Action = "register"
	Login      Action = "login"
	RoomCode   Action = "room_code"
)

func Default() Limits {
	return Limits{
		ZipBytes:      50 << 20,
		UnpackedBytes: 100 << 20,
		ImageBytes:    2 << 20,
		Cards:         500,
		PrivateSets:   5,
		UploadDisk:    5 << 30,
		RoomTTL:       3 * time.Hour,
		RoomExtension: 3 * time.Hour,
		Rooms:         200,
		RoomsPerIP:    10,
		Players:       12,
		HostAway:      2 * time.Minute,
		Viewers:       30,
		CardsPerHand:  20,
		Rates: map[Action]int{
			CreateRoom: 30,
			Upload:     40,
			Register:   10,
			Login:      40,
			RoomCode:   200,
		},
	}
}

// PrivateSetExpiry is when an unpublished set created at t is deleted.
func (l Limits) PrivateSetExpiry(t time.Time) time.Time {
	if l.PrivateSetTTL > 0 {
		return t.Add(l.PrivateSetTTL)
	}
	return t.AddDate(0, 6, 0)
}
