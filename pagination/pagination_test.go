package pagination_test

import (
	"context"
	"errors"
	"testing"

	"github.com/iamkanishka/marqeta-go/pagination"
)

type item struct{ ID int }

type listParams struct {
	pagination.Params
	Filter string
}

func (p listParams) Cursor() pagination.Params { return p.Params }
func (p listParams) WithCursor(c pagination.Params) listParams {
	p.Params = c
	return p
}

func page(data []item, isMore bool, startIndex int) *pagination.Page[item] {
	return &pagination.Page[item]{
		Count:      len(data),
		StartIndex: startIndex,
		EndIndex:   startIndex + len(data) - 1,
		IsMore:     isMore,
		Data:       data,
	}
}

func TestAll_IteratesAcrossPages(t *testing.T) {
	calls := 0
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		calls++
		switch p.StartIndex {
		case 0:
			return page([]item{{1}, {2}}, true, 0), nil
		case 2:
			return page([]item{{3}}, false, 2), nil
		}
		t.Fatalf("unexpected start_index %d", p.StartIndex)
		return nil, nil
	}

	var got []int
	for it, err := range pagination.All(context.Background(), list, listParams{Params: pagination.Params{Count: 2}}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got = append(got, it.ID)
	}

	want := []int{1, 2, 3}
	if !equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if calls != 2 {
		t.Errorf("list called %d times, want 2", calls)
	}
}

func TestAll_StopsExactlyOncePerPage_OnExactBoundary(t *testing.T) {
	// Regression test: when the last page returns exactly Count items but
	// IsMore is false, the iterator must NOT make one more wasted request.
	calls := 0
	list := func(_ context.Context, _ listParams) (*pagination.Page[item], error) {
		calls++
		return page([]item{{1}, {2}}, false, 0), nil
	}

	got, err := pagination.Collect(context.Background(), list, listParams{Params: pagination.Params{Count: 2}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got %d items, want 2", len(got))
	}
	if calls != 1 {
		t.Errorf("list called %d times, want exactly 1 (no trailing empty-page request)", calls)
	}
}

func TestAll_StopsOnFirstError(t *testing.T) {
	wantErr := errors.New("boom")
	list := func(_ context.Context, _ listParams) (*pagination.Page[item], error) {
		return nil, wantErr
	}

	var sawErr error
	count := 0
	for _, err := range pagination.All(context.Background(), list, listParams{}) {
		count++
		sawErr = err
	}

	if count != 1 {
		t.Errorf("iterated %d times, want exactly 1 (the error)", count)
	}
	if !errors.Is(sawErr, wantErr) {
		t.Errorf("got error %v, want %v", sawErr, wantErr)
	}
}

func TestAll_BreaksEarlyWithoutFetchingFurtherPages(t *testing.T) {
	calls := 0
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		calls++
		start := p.StartIndex
		data := make([]item, 100)
		for i := range data {
			data[i] = item{start + i}
		}
		return page(data, true, start), nil
	}

	count := 0
	for range pagination.All(context.Background(), list, listParams{}) {
		count++
		if count >= 5 {
			break
		}
	}

	if count != 5 {
		t.Errorf("got %d items, want 5", count)
	}
	if calls != 1 {
		t.Errorf("list called %d times, want exactly 1 (early break should avoid further pages)", calls)
	}
}

func TestCollect_EmptyResultSet(t *testing.T) {
	list := func(_ context.Context, _ listParams) (*pagination.Page[item], error) {
		return page(nil, false, 0), nil
	}
	got, err := pagination.Collect(context.Background(), list, listParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d items, want 0", len(got))
	}
}

func TestTake_StopsAtRequestedCount(t *testing.T) {
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		start := p.StartIndex
		data := make([]item, 20)
		for i := range data {
			data[i] = item{start + i}
		}
		return page(data, true, start), nil
	}

	got, err := pagination.Take(context.Background(), list, listParams{}, 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 7 {
		t.Errorf("got %d items, want 7", len(got))
	}
}

func TestPages_YieldsPageMetadata(t *testing.T) {
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		switch p.StartIndex {
		case 0:
			return page([]item{{1}}, true, 0), nil
		default:
			return page([]item{{2}}, false, 1), nil
		}
	}

	var pageCount int
	for pg, err := range pagination.Pages(context.Background(), list, listParams{Params: pagination.Params{Count: 1}}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		pageCount++
		if len(pg.Data) != 1 {
			t.Errorf("page %d: got %d items, want 1", pageCount, len(pg.Data))
		}
	}
	if pageCount != 2 {
		t.Errorf("got %d pages, want 2", pageCount)
	}
}

func TestAll_DefaultsCountTo100WhenUnset(t *testing.T) {
	var sawCount int
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		sawCount = p.Count
		return page(nil, false, 0), nil
	}

	for range pagination.All(context.Background(), list, listParams{}) {
	}

	if sawCount != 100 {
		t.Errorf("got Count=%d on first request, want default of 100", sawCount)
	}
}

func TestAll_PreservesCallerProvidedCount(t *testing.T) {
	var sawCount int
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		sawCount = p.Count
		return page(nil, false, 0), nil
	}

	for range pagination.All(context.Background(), list, listParams{Params: pagination.Params{Count: 7}}) {
	}

	if sawCount != 7 {
		t.Errorf("got Count=%d, want caller-provided 7", sawCount)
	}
}

func TestAll_PreservesNonPaginationFields(t *testing.T) {
	var sawFilter string
	list := func(_ context.Context, p listParams) (*pagination.Page[item], error) {
		sawFilter = p.Filter
		switch p.StartIndex {
		case 0:
			return page([]item{{1}}, true, 0), nil
		default:
			return page([]item{{2}}, false, 1), nil
		}
	}

	for range pagination.All(context.Background(), list, listParams{Filter: "active", Params: pagination.Params{Count: 1}}) {
		if sawFilter != "active" {
			t.Errorf("Filter = %q on a later page, want it preserved as %q", sawFilter, "active")
		}
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
