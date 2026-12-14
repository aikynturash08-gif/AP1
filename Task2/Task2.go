package main

import (
	"fmt"
	"sort"
	"strings"
)

type Inventory map[string]map[string]int

func Add(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if inv[branch] == nil {
		inv[branch] = make(map[string]int)
	}
	inv[branch][isbn] += n
	return nil
}

func Remove(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	books, ok := inv[branch]
	if !ok {
		return fmt.Errorf("unknown branch %q", branch)
	}
	have := books[isbn]
	if have < n {
		return fmt.Errorf("branch %s has only %d copies of %s", branch, have, isbn)
	}
	if have == n {
		delete(books, isbn)
		if len(books) == 0 {
			delete(inv, branch)
		}
	} else {
		books[isbn] = have - n
	}
	return nil
}

func Transfer(inv Inventory, from, to, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if from == to {
		return fmt.Errorf("cannot transfer within branch %s", from)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("cannot transfer: %w", err)
	}
	if err := Add(inv, to, isbn, n); err != nil {
		return err
	}
	return nil
}

func Total(inv Inventory, isbn string) int {
	sum := 0
	for _, books := range inv {
		sum += books[isbn]
	}
	return sum
}

func Report(inv Inventory) string {
	branches := make([]string, 0, len(inv))
	for b := range inv {
		branches = append(branches, b)
	}
	sort.Strings(branches)

	lines := make([]string, 0, len(branches))
	for _, b := range branches {
		books := inv[b]
		isbns := make([]string, 0, len(books))
		for isbn := range books {
			isbns = append(isbns, isbn)
		}
		sort.Strings(isbns)

		parts := make([]string, 0, len(isbns))
		for _, isbn := range isbns {
			parts = append(parts, fmt.Sprintf("%s=%d", isbn, books[isbn]))
		}
		lines = append(lines, fmt.Sprintf("%s: %s", b, strings.Join(parts, ", ")))
	}
	return strings.Join(lines, "\n")
}

func printErr(err error) {
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
}

func main() {
	inv := make(Inventory)
	_ = Add(inv, "Astana", "0306406152", 5)
	_ = Add(inv, "Astana", "123456789X", 2)
	_ = Add(inv, "Almaty", "0306406152", 1)
	_ = Add(inv, "Shymkent", "123456789X", 1)

	fmt.Println(Report(inv))
	fmt.Printf("total 0306406152: %d\n", Total(inv, "0306406152"))

	printErr(Add(inv, "Aktobe", "0306406152", -2))
	printErr(Transfer(inv, "Astana", "Almaty", "123456789X", 5))
	printErr(Transfer(inv, "Astana", "Astana", "0306406152", 1))

	_ = Transfer(inv, "Astana", "Almaty", "0306406152", 2)
	_ = Remove(inv, "Almaty", "0306406152", 3)
	_ = Remove(inv, "Shymkent", "123456789X", 1)
	_ = Remove(inv, "Astana", "123456789X", 4)
	_ = Transfer(inv, "Almaty", "Astana", "123456789X", 2)
	_ = Transfer(inv, "Astana", "Astana", "123456789X", 1)

	fmt.Println("--- after change ---")
	fmt.Println(Report(inv))
	fmt.Printf("branches: %d | total 0306406152: %d\n", len(inv), Total(inv, "0306406152"))
}
