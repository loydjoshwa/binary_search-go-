package main

import "fmt"

func binary(arr []int , target int) int{
left:=0
right:=len(arr)-1

for left<=right{
	mid:=(left+right)/2
     if arr[mid]==target {
		return mid
	 }else if arr[mid]<target {
		left=mid+1
	 }else {
		right=mid-1
	 }
}
return -1
}

func main() {
	fmt.Println("binary search")
	arr:=[]int{10,20,30,40,50,60,70,80}
	target:=20

	i:=binary(arr,target)
	fmt.Println("index:",i)
}