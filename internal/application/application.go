package application

import (
	"fmt"
	"time"

	"plsremberdaily/assets"
)

type Platform interface {
	Acquire() (release func(), acquired bool, err error)
	RegisterStartup() error
	WaitUntilReady() error
	Play(video assets.Video, beforePlayback func() error) error
	Update() error
}

type Reminder interface {
	AllowMultipleRuns() bool
	ShouldShowToday(time.Time) (bool, error)
	MarkShownToday(time.Time) error
}

type Schedule interface {
	Video(time.Time) assets.Video
}

type Clock interface {
	Now() time.Time
	Sleep(time.Duration)
}

type Logger interface {
	Printf(string, ...any)
}

type Runner struct {
	platform  Platform
	reminder  Reminder
	schedule  Schedule
	clock     Clock
	logger    Logger
	skipVideo bool
}

func NewRunner(
	platform Platform,
	reminder Reminder,
	schedule Schedule,
	clock Clock,
	logger Logger,
	skipVideo bool,
) Runner {
	return Runner{
		platform:  platform,
		reminder:  reminder,
		schedule:  schedule,
		clock:     clock,
		logger:    logger,
		skipVideo: skipVideo,
	}
}

func (runner Runner) Run() error {
	release, acquired, err := runner.platform.Acquire()
	if err != nil {
		return err
	}

	if !acquired {
		return nil
	}
	defer release()

	if err := runner.platform.RegisterStartup(); err != nil {
		runner.logger.Printf("register startup: %v", err)
	}

	if err := runner.platform.WaitUntilReady(); err != nil {
		return err
	}

	if runner.skipVideo {
		runner.update()
		return nil
	}

	if !runner.reminder.AllowMultipleRuns() {
		show, err := runner.reminder.ShouldShowToday(runner.clock.Now())
		if err != nil {
			return err
		}

		if !show {
			return nil
		}
	}

	waitForStartup(runner.clock)

	video := runner.schedule.Video(runner.clock.Now())
	err = runner.platform.Play(video, func() error {
		if err := runner.reminder.MarkShownToday(runner.clock.Now()); err != nil {
			return fmt.Errorf("mark reminder as shown: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	runner.update()

	return nil
}

func (runner Runner) update() {
	if err := runner.platform.Update(); err != nil {
		runner.logger.Printf("update: %v", err)
	}
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now()
}

func (SystemClock) Sleep(duration time.Duration) {
	time.Sleep(duration)
}
