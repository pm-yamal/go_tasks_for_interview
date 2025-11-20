// Напишите функцию, принимающую два массива и возвращающую пересечение этих массивов
// Пример:
// Input: [1 2 3], [1 2]
// Output: [1 2]
// Решение через 2 указателя

package main

import "fmt"

func intersect(nums1 []int, nums2 []int) []int {
	p1 := 0
	p2 := 0
	var result []int
	for p1 < len(nums1) && p2 < len(nums2) {
		if nums1[p1] > nums2[p2] {
			p2++
		} else if nums1[p1] < nums2[p2] {
			p1++
		} else {
			result = append(result, nums1[p1])
			p1++
			p2++
		}
	}
	return result
}

func main() {
	nums1 := []int{1, 2, 3, 4, 7, 7, 8}
	nums2 := []int{2, 3, 4, 5, 7, 7, 9}
	fmt.Println(intersect(nums1, nums2)) // [2 3 4 7 7]
}

/*
Работает только на отсортированных массивах
Так как мы можем иметь дубликаты то на каждой итерации сравниваем на равенство оба указателя
и если они равны двигаем оба указателя и прибавляем ответ иначе двигаем указатель,
который указывает на меньшее значение
*/
