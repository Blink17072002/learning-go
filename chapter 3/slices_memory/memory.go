package main

import "fmt"

func main() {
	x := []string{"a", "b", "c", "d"}
	y := x[:2]
	z := x[1:]
	x[1] = "y"
	y[0] = "x"
	z[1] = "z"
	fmt.Println("x:", x) // x: [x y z d]
	fmt.Println("y:", y) // y: [x y]
	fmt.Println("z:", z) // z: [y z d]
	fmt.Println("-------------------------------------")

	// append makes overlapping slices more confusing
	a := []string{"a", "b", "c", "d"}
	b := a[:2]
	fmt.Println(cap(a), cap(b)) // 4 4
	b = append(b, "z")
	fmt.Println("a:", a) // x: [a b z d]
	fmt.Println("b:", b) // y: [a b z]
	fmt.Println("-------------------------------------")

	d := make([]string, 0, 5)
	d = append(d, "a", "b", "c", "d")
	fmt.Println("d:", d)

	e := d[:2] // [a b]
	fmt.Println("e:", e)

	f := d[2:] // [c d]
	fmt.Println("f:", f)

	fmt.Println(cap(d), cap(e), cap(f)) // 5 5 3
	// cap of slice = cap_original - starting index or offset of slice
	//  cap(e) = 5 - 0 = 5, cap(f) = 5 - 2 = 3

	e = append(e, "i", "j", "k") // [a b i j k]
	fmt.Println("e:", e)

	d = append(d, "x") // [a b i j x] because it has a set cap of 5 (through make), can't go beyond it
	fmt.Println("d:", d)

	f = append(f, "y") // [i j y] cap of 3
	fmt.Println("f:", f)

	fmt.Println("d:", d) // [a b i j y]
	fmt.Println("e:", e) // [a b i j y]
	fmt.Println("f:", f) // [i j y]
	// Conclusion: Never append subslices, only parent slices
	fmt.Println("-------------------------------------")

	g := make([]string, 0, 5)
	g = append(g, "a", "b", "c", "d")
	h := g[:2:2] // third offset or index indicates the last position in parent slice available to subslice
	i := g[2:4:4]
	fmt.Println("cap g:", cap(g), "cap h:", cap(h), "cap i:", cap(i)) // 5 2 2 (last index is exclusive)
	fmt.Println("g:", g)                                              // [a b c d]
	fmt.Println("h:", h)                                              // [a b]
	fmt.Println("i:", i)                                              // [c d]
}
