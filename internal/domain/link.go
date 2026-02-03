package domain

import (
	"regexp"
)

const NeedLen = 10

var needShortRegexp = regexp.MustCompile(`^[a-zA-Z0-9_]{10}$`)

type Link struct {
	LinkOrigBody  string
	LinkShortBody string
}

func NewLink(orig, short string) (*Link, error) {
	if len(short) != NeedLen { //Если бы не regexp и символы были бы не UTF8 я бы использовал utf8.RuneCountInString
		return nil, ErrShortStringTooSmall
	}
	if orig == "" {
		return nil, ErrOrigLinkEmpty
	}
	if !needShortRegexp.MatchString(short) {
		return nil, ErrShortStringNotInRegexp
	}
	return &Link{
		LinkOrigBody:  orig,
		LinkShortBody: short,
	}, nil
}
