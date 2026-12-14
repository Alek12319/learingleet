package mysorts

import (
	// "log/slog"
	 "cmp"
)

func BinarySearch(nums []int,target int) int{
	err_res:=-1
	if len(nums)==0 {
		return err_res
	}

	length:=len(nums)
	l,r:=0,length-1

	for l<=r  {

		mid:=l+(r-l)/2
	
		if nums[mid]==target {
			return mid
		} else if nums[mid] > target {
			r=mid-1
		} else {
			l=mid+1
		}
	}
	return err_res

}

func QuickSort[T cmp.Ordered] (nums []T ) []T {

	nums_len := len(nums)

	var quick_sort_func func(arr []T, l, r int)
	quick_sort_func = func(arr []T, l, r int) {
		if l >= r {
			return
		}

		left, right,target := l, r,arr[l]
		for left < right {
			for right > left && arr[right] >= target {
				right--
			}

			for right > left && arr[left] <= target {
				left++
			}
			arr[left], arr[right] = arr[right], arr[left]

		}
		arr[l] = arr[left]
		arr[left] = target
		
		quick_sort_func(arr, l, left-1)
		quick_sort_func(arr, left+1, r)

	}

	quick_sort_func(nums, 0, nums_len-1)

	return nums

}
