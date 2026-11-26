// Задача 2: прочитать пять натуральных чисел, отсортировать по убыванию
// и показать результат, максимум, минимум и среднее арифметическое
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// count: сколько чисел ждём на входе
const count = 5

func main() {
	// Приглашение печатаем в stderr, чтобы в stdout остался только результат
	fmt.Fprintf(os.Stderr, "Введите %d натуральных чисел: ", count)

	nums, err := readNumbers(os.Stdin, count)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}

	sort.Slice(nums, func(i, j int) bool {
		return nums[i] > nums[j]
	})

	sum := 0
	for _, n := range nums {
		sum += n
	}
	average := float64(sum) / float64(len(nums))

	fmt.Printf("Отсортированные элементы: %s\n", joinInts(nums))
	fmt.Printf("Самое большое число: %d\n", nums[0])
	fmt.Printf("Самое маленькое число: %d\n", nums[len(nums)-1])
	fmt.Printf("Среднее-арифметическое: %g\n", average)
}

// readNumbers читает n натуральных чисел, разделённых пробелами или переводами строк
func readNumbers(r io.Reader, n int) ([]int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)

	nums := make([]int, 0, n)
	for scanner.Scan() && len(nums) < n {
		token := scanner.Text()
		value, err := strconv.Atoi(token)
		if err != nil {
			return nil, fmt.Errorf("«%s» не является целым числом", token)
		}
		if value <= 0 {
			return nil, fmt.Errorf("число %d не является натуральным", value)
		}
		nums = append(nums, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(nums) < n {
		return nil, fmt.Errorf("нужно %d чисел, получено %d", n, len(nums))
	}
	return nums, nil
}

func joinInts(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, " ")
}
