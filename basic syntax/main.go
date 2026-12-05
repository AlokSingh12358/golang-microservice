package main

import (
	"fmt"
)

func main() {
	fmt.Println("This is first print statement.")
	simpleMathOperations(10,20,30);
	loopAndConditionals(15);
	slicesAndArrays(10);
}

func slicesAndArrays(num int){
	var arr1 [3]int
	for i:=0;i<3;i++{
		arr1[i] = i+1
	}

	arr2 := [3]int{1,4,9};

	for i:=0;i<len(arr2);i++ {
		fmt.Printf("for index %v, arr1 has %v and arr2 has %v\n",i,arr1[i],arr2[i]);
	}

	var slice1 []int
	for i:=0;i<10;i++ {
		slice1 = append(slice1, i, i*5)
	}

	slice2 := []int{1,2,3,4,5}

	for i:=0;i<len(slice1) || i<len(slice2);i++{
		fmt.Printf("For step %v :---------------- \n",i)
		if i< len(slice1) {
			fmt.Printf("slice 1 has %v\n", slice1[i])
		}
		if(i<len(slice2)) {
			fmt.Printf("slice 2 has %v\n", slice2[i])
		}
	}

	numberToFind :=5
	var arrTest1 [10]int
	arrTest1 = [10]int{1,2,3,4,5,6,7,8,9,10}
	sliceTest1 := []int{1,2,3,4,0,6,7,8,5,10}
	fmt.Printf("Going to find for this number :\n%v\nin this array :\n%v\n and in this slice :\n%v\n", numberToFind, arrTest1, sliceTest1)
	foundInArray := false
	var foundInSlice bool = false
	fmt.Printf("We are going to find it twice in both.\n")
	var control int=2;
	outerloop:
	for j:=0;j<5;j++{
		foundInArray=false
		foundInSlice=false
		for i:=0;i<len(arrTest1) || i<len(sliceTest1);i++ {
			if control == 0 {
				break outerloop
			}
			if !foundInArray{
				if arrTest1[i]==numberToFind {
					fmt.Printf("Found in array 1\n")
					foundInArray=true
				}
			}

			if !foundInSlice{
				if sliceTest1[i]==numberToFind {
					fmt.Printf("Found in array 2\n")
					foundInSlice=true
				}
			}
		}
		control = control-1
	}

	var array5 [5]int
	array5 = [5]int{1,2,3,4,5}
	slice5:= []int{6,7,8,9,10}
	for i:=0;i<len(array5);i++ {
		slice5=append(slice5, array5[i])
	}
	for i:=0;i<len(slice5);i++ {
		fmt.Printf("-------------------Slice %v element is %v\n", i, slice5[i])
	}
}

func loopAndConditionals(loopLength int){
	for i:=0;i<loopLength;i++{
		fmt.Printf("We are on line number %v and the loop element is %v\n", (i+1), i)
	}

	for i:=1;i<=15;i++ {
		if(i%6==0) {
			fmt.Printf("BeePom\n")
		} else if i%3==0 {
			fmt.Printf("Pom\n")
		} else if i%2==0 {
			fmt.Printf("Bee\n")
		}else{
			fmt.Printf("%v\n",i)
		}
	}

	var a int = 5
	for i:=0;i<=a;i++ {
		if i <= 2 {
			fmt.Printf("-------------------i is less than or equal to 2\n")
		} else if i <5 {
			fmt.Printf("-------------------i is between 3 and 4\n")
		} else {
			fmt.Printf("-------------------i is 5\n")
		}
	}
}


func simpleMathOperations(a int, b int, c int) {
	var multiply = a*b*c;
	var addition int = a+b+c;
	division := float64(a+b)/float64(c);
	mod := (a+b)%c;
	fmt.Printf("Multiply is :%v\n",multiply);
	fmt.Println("Divide is : " , division);
	fmt.Println("Add is : ",addition,"\nfinally, mod is ", mod);
	var anan int
	anan = 20
	bnan :=10
	fmt.Printf("-------------------Value of a is %v and b is %v\n", anan, bnan)
}