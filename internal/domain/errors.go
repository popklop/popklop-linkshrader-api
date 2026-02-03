package domain

import "errors"

var (
	ErrShortStringTooSmall    = errors.New("result string too small")
	ErrOrigLinkEmpty          = errors.New("orig link is empty")
	ErrShortStringNotInRegexp = errors.New("short link is not in regexp")
	ErrNotFound               = errors.New("link doesn't exist")
)
