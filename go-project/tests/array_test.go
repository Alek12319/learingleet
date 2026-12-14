package tests

import (
	"leet/internal/mysorts"
	"slices"
	"testing"


)

func TestQuickSort(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{
			name: "nil_slice",
			in:   nil,
			want: nil,
		},
		{
			name: "empty_slice",
			in:   []int{},
			want: []int{},
		},
		{
			name: "single_element",
			in:   []int{1},
			want: []int{1},
		},
		{
			name: "already_sorted",
			in:   []int{1, 2, 3},
			want: []int{1, 2, 3},
		},
		{
			name: "reverse_sorted",
			in:   []int{5, 4, 3, 2, 1},
			want: []int{1, 2, 3, 4, 5},
		},
		{
			name: "with_duplicates_and_negatives",
			in:   []int{3, -1, 2, 3, 0, -1},
			want: []int{-1, -1, 0, 2, 3, 3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// 如果 QuickSort 会原地修改输入切片，建议先拷贝一份：
			// input := slices.Clone(tc.in)
			got := mysorts.QuickSort(tc.in)

			if !slices.Equal(got, tc.want) {
				t.Errorf("QuickSort(%v) = %v, want %v",tc.in, got, tc.want)
			}
		})
	}
}


func TestBinarySeach(t *testing.T){
	tests:=[]struct {
		name string
		in []int
		target int
		expect int
	}{
		{
			name: "nil_slice",
			in:   nil,
			target: -1,
			expect: -1,
		},
		{
			name: "single_element_1",
			in:   []int{1},
			target: 1,
			expect: 0,
		},
		{
			name: "single_element_2",
			in:   []int{1},
			target: 3,
			expect: -1,
		},
		{
			name: "double_element_1",
			in:   []int{1,2},
			target: 1,
			expect: 0,
		},
		{
			name: "double_element_2",
			in:   []int{1,2},
			target: 3,
			expect: -1,
		},
		{
			name: "multi_element_1",
			in:   []int{1,2,3,4,5,6},
			target: 5,
			expect: 4,
		},
		{
			name: "multi_element_2",
			in:   []int{1,2,3,4,5,6},
			target: 6,
			expect: 5,
		},
	}
	for _,tc:=range tests {
		t.Run(tc.name,func(t *testing.T){
			got:=mysorts.BinarySearch(tc.in,tc.target)
			if got !=tc.expect {
				t.Errorf("BinarySearch(%v,%v) = %v, want %v",tc.in,tc.target, got, tc.expect)
			}
		})
	}
	
}