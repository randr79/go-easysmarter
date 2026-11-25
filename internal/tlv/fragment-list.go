package tlv

import (
	"fmt"
	"slices"
	"sync"
)

const DefaultChunkSize = 1000

type EmptyListError struct{}

func (EmptyListError) Error() string {
	return fmt.Sprintf("list of %T is empty", TLV{})
}

type IncompleteListError struct{}

func (icl IncompleteListError) Error() string {
	return fmt.Sprintf("list of %T is incomplete", TLV{})
}

type NonUniformListError struct {
	base  any
	add   any
	index int
}

func (icl NonUniformListError) Error() string {
	return fmt.Sprintf("inconsistent %T type can't add %v to %v at position %d", TLV{}, icl.add, icl.base, icl.index)
}

type FragmentList struct {
	mux       sync.RWMutex
	fragments []*TLV
}

// Assign stores a fragment at its zero-based protocol offset.
func (f *FragmentList) Assign(index uint16, fragment TLV) {
	if f == nil {
		return
	}
	f.mux.Lock()
	defer f.mux.Unlock()

	fragments := f.fragments
	if grow := int(index) - (len(fragments) - 1); grow > 0 {
		fragments = append(fragments, make([]*TLV, grow)...)
	}

	stored := fragment
	stored.Value = append([]byte(nil), fragment.Value...)
	fragments[index] = &stored
	f.fragments = fragments
}

func (fl *FragmentList) Join() (TLV, error) {
	if fl == nil {
		return TLV{}, EmptyListError{}
	}

	fl.mux.RLock()
	defer fl.mux.RUnlock()
	if len(fl.fragments) == 0 {
		return TLV{}, EmptyListError{}
	}
	if firstEmpty := slices.Index(fl.fragments, nil); firstEmpty != -1 {
		return TLV{}, IncompleteListError{}
	}

	result := TLV{
		Type: fl.fragments[0].Type,
	}

	for i := len(fl.fragments); i > 0; i-- {
		if ft := fl.fragments[i-1].Type; ft != result.Type {
			return TLV{}, NonUniformListError{base: result.Type, add: ft, index: i - 1}
		} else {
			result.Value = append(result.Value, fl.fragments[i-1].Value...)
		}
	}
	return result, nil
}

func NewFragmentList() *FragmentList {
	return &FragmentList{
		fragments: make([]*TLV, 0),
	}
}
