package service

import "errors"

var (
	ErrGoalNotFound            = errors.New("goal not found")
	ErrForbidden               = errors.New("access denied")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
)
