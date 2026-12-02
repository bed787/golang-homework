package domain

import "errors"

type Movie struct {
	ID       int64
	Title    string
	Year     int32
	Director string
}

type LoadFailure struct {
	ID      int64
	Message string
}

type LoadResult struct {
	Movies   []Movie
	Failures []LoadFailure
}

var ErrInvalidRange = errors.New("invalid range: expected 1 <= from <= to")
var ErrNotFound = errors.New("movie not found")
