// Package pagination provides generic helpers for traversing Marqeta's
// cursor-style paginated list endpoints.
//
// Marqeta paginates with a count (page size) and start_index (offset);
// responses report IsMore to indicate whether further pages exist. This
// package turns that protocol into idiomatic Go iterators so callers can
// write:
//
//	for user, err := range pagination.All(ctx, client.Users.List, marqeta.UserListParams{}) {
//	    if err != nil {
//	        return err
//	    }
//	    fmt.Println(user.Email)
//	}
//
// # Design
//
// Every resource-specific list-params type embeds [Params] by value and
// implements the small [Filter] interface (two one-line methods) so the
// generic helpers here can read and advance the pagination cursor without
// knowing anything else about that resource. See any concrete params type
// in the core, credit, or diva packages for the embedding pattern.
package pagination

import (
	"context"
	"iter"
)

// Params is the subset of list-request fields every paginated Marqeta
// endpoint accepts. Resource-specific list-params types embed Params by
// value and implement [Filter] (two trivial methods) to opt into the
// generic helpers in this package.
type Params struct {
	// Count is the page size. Marqeta defaults to 5 and caps at 100 for
	// most endpoints; this package defaults to 100 when zero to minimize
	// round trips for full-collection iteration.
	Count int `url:"count,omitempty"`
	// StartIndex is the zero-based offset of the first record to return.
	StartIndex int `url:"start_index,omitempty"`
}

// Filter is implemented by every resource's list-params type to expose its
// embedded [Params] generically. Implementations are typically one line
// each:
//
//	type UserListParams struct {
//	    pagination.Params
//	    SearchType string
//	}
//
//	func (p UserListParams) Cursor() pagination.Params { return p.Params }
//	func (p UserListParams) WithCursor(c pagination.Params) UserListParams {
//	    p.Params = c
//	    return p
//	}
//
// Implementations should use a value receiver and return an updated copy
// from WithCursor, matching the immutable-update style used throughout
// this SDK.
type Filter[Self any] interface {
	Cursor() Params
	WithCursor(Params) Self
}

// Page is the shape every paginated Marqeta list response shares,
// parameterized by the element type T.
type Page[T any] struct {
	Count      int  `json:"count"`
	StartIndex int  `json:"start_index"`
	EndIndex   int  `json:"end_index"`
	IsMore     bool `json:"is_more"`
	Data       []T  `json:"data"`
}

// ListFunc fetches a single page of T given params P. Every resource's
// List method satisfies this signature for its own element and params
// types.
type ListFunc[T any, P Filter[P]] func(ctx context.Context, params P) (*Page[T], error)

// next computes the params for the next page given the previous page's
// metadata, or ok == false when no further pages exist. It relies solely
// on IsMore from the response, since that is the only reliable
// continuation signal Marqeta provides; inferring "more" from a full page
// would risk one wasted trailing request whenever a result set lands
// exactly on a page boundary.
func next[P Filter[P]](count int, isMore bool, current P) (P, bool) {
	if !isMore || count == 0 {
		var zero P
		return zero, false
	}
	cursor := current.Cursor()
	cursor.StartIndex += count
	return current.WithCursor(cursor), true
}

func withDefaultCount[P Filter[P]](params P) P {
	cursor := params.Cursor()
	if cursor.Count == 0 {
		cursor.Count = 100
		return params.WithCursor(cursor)
	}
	return params
}

// All returns an iterator over every item across every page, fetching
// subsequent pages lazily as the caller advances the iteration. Iteration
// stops and yields the error if any page fetch fails.
//
// All defaults Count to 100 when the caller's initial params leave it
// unset (zero), to minimize the number of HTTP round trips for large
// result sets.
func All[T any, P Filter[P]](ctx context.Context, list ListFunc[T, P], params P) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		current := withDefaultCount(params)

		for {
			page, err := list(ctx, current)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}

			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}

			nextParams, ok := next(page.Count, page.IsMore, current)
			if !ok {
				return
			}
			current = nextParams
		}
	}
}

// Pages returns an iterator over whole pages rather than individual items,
// for callers who want access to page-level metadata (Count, IsMore, etc.)
// as they iterate.
func Pages[T any, P Filter[P]](ctx context.Context, list ListFunc[T, P], params P) iter.Seq2[*Page[T], error] {
	return func(yield func(*Page[T], error) bool) {
		current := withDefaultCount(params)

		for {
			page, err := list(ctx, current)
			if err != nil {
				yield(nil, err)
				return
			}

			if !yield(page, nil) {
				return
			}

			nextParams, ok := next(page.Count, page.IsMore, current)
			if !ok {
				return
			}
			current = nextParams
		}
	}
}

// Collect drains the All iterator into a single slice. Prefer All directly
// for large result sets, since Collect loads everything into memory.
func Collect[T any, P Filter[P]](ctx context.Context, list ListFunc[T, P], params P) ([]T, error) {
	var out []T
	for item, err := range All(ctx, list, params) {
		if err != nil {
			return out, err
		}
		out = append(out, item)
	}
	return out, nil
}

// Take collects at most n items, stopping early without fetching further
// pages once n items have been gathered.
func Take[T any, P Filter[P]](ctx context.Context, list ListFunc[T, P], params P, n int) ([]T, error) {
	out := make([]T, 0, n)
	var iterErr error
	for item, err := range All(ctx, list, params) {
		if err != nil {
			iterErr = err
			break
		}
		out = append(out, item)
		if len(out) >= n {
			break
		}
	}
	return out, iterErr
}
