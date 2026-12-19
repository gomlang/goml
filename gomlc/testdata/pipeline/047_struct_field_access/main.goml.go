package main

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_FloatNatural struct {
    words *_goml_vec_uint32
}

type _goml_ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator _goml_FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type _goml_Point struct {
    x int32
    y int32
}

type _goml_Ordering uint8

func main0() int32 {
    var p _goml_Point
    var base int32 = 5
    var t7 int32 = base + 1
    var t8 _goml_Point = _goml_Point{
        x: base,
        y: t7,
    }
    p = t8
    var t0 int32 = p.x
    var t1 int32 = t0 + 1
    var t2 int32 = p.y
    var t3 int32 = t2 - 2
    var t4 int32
    var t6 int32 = t1 + t3
    t4 = t6
    var t5 int32 = t1 + t4
    return t5
}

func main() {
    main0()
}
