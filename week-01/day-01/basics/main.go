package main

import "fmt"

func main() {
    var i int
    var i64 int64
    var f64 float64
    var b bool
    var s string

    fmt.Println("Zero values")
    fmt.Printf("%T = %#v\n", i, i)
    fmt.Printf("%T = %#v\n", i64, i64)
    fmt.Printf("%T = %#v\n", f64, f64)
    fmt.Printf("%T = %#v\n", b, b)
    fmt.Printf("%T = %#v\n", s, s)

    x := 42
    y := int64(x)
    fmt.Println("\n := и приведение")
    fmt.Printf("x (%T) = %d\n", x, x)
    fmt.Printf("y (%T) = %d\n", y, y)

    var a32 int32 = 2_147_483_647
    var b32 int32 = 2_147_483_647
    sum32 := a32 + b32
    fmt.Println("\n Переполнение int32")
    fmt.Printf("a32 = %d, b32 = %d\n", a32, b32)
    fmt.Printf("sum32 (int32) = %d переполнение!\n", sum32)

    var a64 int64 = 2_147_483_647
    var b64 int64 = 2_147_483_647
    sum64 := a64 + b64
    fmt.Println("\n Без переполнения в int64")
    fmt.Printf("a64 = %d, b64 = %d\n", a64, b64)
    fmt.Printf("sum64 (int64) = %d\n", sum64)

    fmt.Println("\n Приведение переполненного int32 к int64")
    fmt.Printf("int64(sum32) = %d (значение уже потеряно)\n", int64(sum32))
}