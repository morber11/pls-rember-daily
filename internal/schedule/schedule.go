package schedule

import (
	"math/rand/v2"
	"time"

	"plsremberdaily/assets"
)

type scheduledVideo struct {
	matches func(time.Time) bool
	video   func() assets.Video
}

var scheduledVideos = []scheduledVideo{
	{matches: onDate(time.September, 21), video: assets.SemberVideo},  // sember
	{matches: isFridayThe13th, video: assets.EvilVideo},               // fri 13th - EVIL
	{matches: onDate(time.September, 9), video: assets.CirnoDayVideo}, // cirno day
}

func onDate(month time.Month, day int) func(time.Time) bool {
	return func(now time.Time) bool {
		return now.Month() == month && now.Day() == day
	}
}

func isFridayThe13th(now time.Time) bool {
	return now.Weekday() == time.Friday && now.Day() == 13
}

func Video(now time.Time) assets.Video {
	for _, scheduled := range scheduledVideos {
		if scheduled.matches(now) {
			return scheduled.video()
		}
	}

	return selectFallbackVideo()
}

func selectFallbackVideo() assets.Video {
	if rand.IntN(100) == 0 {
		return assets.CoolAnimation()
	}

	return assets.GetDefaultVideo()
}
