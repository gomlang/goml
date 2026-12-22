package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_int struct {
    items []int
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
}

type _goml_vec_string struct {
    items []string
}

func vec_new__string() *_goml_vec_string {
    return &_goml_vec_string{
        items: nil,
    }
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
    return int(len(vec.items))
}

type _goml_vec_Pair struct {
    items []_goml_Pair
}

func vec_get__Pair(vec *_goml_vec_Pair, index int) _goml_Pair {
    return vec.items[index]
}

func vec_len__Pair(vec *_goml_vec_Pair) int {
    return int(len(vec.items))
}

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

type _goml_Pair struct {
    left int
    right int
}

type _goml_Ordering uint8

func main0() struct{} {
    var t0 [3]int = [3]int{1, 2, 3}
    var values *_goml_vec_int = func(values [3]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [3]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var t1 bool = _goml_Vec_isize_contains(values, 2)
    var t2 string = _goml_runtime_core_bool_to_string(t1)
    var t34 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t34)
    var t3 bool = _goml_Vec_isize_contains(values, 9)
    var t4 string = _goml_runtime_core_bool_to_string(t3)
    var t31 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t31)
    var t5 [2]string = [2]string{"alpha", "beta"}
    var names *_goml_vec_string = func(values [2]string) *_goml_vec_string {
        var storage struct {
            vector _goml_vec_string
            values [2]string
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t5)
    var t6 bool = _goml_Vec_string_contains(names, "beta")
    var t7 string = _goml_runtime_core_bool_to_string(t6)
    var t28 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t28)
    var t8 _goml_Pair = _goml_Pair{
        left: 1,
        right: 2,
    }
    var t9 [1]_goml_Pair = [1]_goml_Pair{t8}
    var pairs *_goml_vec_Pair = func(values [1]_goml_Pair) *_goml_vec_Pair {
        var storage struct {
            vector _goml_vec_Pair
            values [1]_goml_Pair
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t9)
    var t10 _goml_Pair = _goml_Pair{
        left: 1,
        right: 2,
    }
    var t11 bool = _goml_Vec_Pair_contains(pairs, t10)
    var t12 string = _goml_runtime_core_bool_to_string(t11)
    var t25 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t25)
    var t13 bool
    var expected int = 3
    t13 = _goml_Vec_isize_contains(values, expected)
    var t14 string = _goml_runtime_core_bool_to_string(t13)
    var t21 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t21)
    var empty *_goml_vec_string = vec_new__string()
    var t15 bool = _goml_Vec_string_contains(empty, "x")
    var t16 string = _goml_runtime_core_bool_to_string(t15)
    var t17 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t17)
    return struct{}{}
}

func _goml_PartialEq_isize_eq(self int, other int) bool {
    return self == other
}

func _goml_Vec_isize_contains(self *_goml_vec_int, expected int) bool {
    var index int = 0
    Loop_loop0:
    for {
        var t0 int = vec_len__int(self)
        if index < t0 {
            var t2 int = vec_get__int(self, index)
            var t3 bool = t2 == expected
            if t3 {
                return true
            }
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return false
}

func _goml_Vec_string_contains(self *_goml_vec_string, expected string) bool {
    var index int = 0
    Loop_loop0:
    for {
        var t0 int = vec_len__string(self)
        if index < t0 {
            var t2 string = vec_get__string(self, index)
            var t3 bool = t2 == expected
            if t3 {
                return true
            }
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return false
}

func _goml_Vec_Pair_contains(self *_goml_vec_Pair, expected _goml_Pair) bool {
    var index int = 0
    Loop_loop0:
    for {
        var t0 int = vec_len__Pair(self)
        if index < t0 {
            var t2 _goml_Pair = vec_get__Pair(self, index)
            var t3 bool
            var t6 bool
            var t10 int = t2.left
            var t11 int = expected.left
            t6 = _goml_PartialEq_isize_eq(t10, t11)
            if t6 {
                var t7 int = t2.right
                var t8 int = expected.right
                t3 = _goml_PartialEq_isize_eq(t7, t8)
                if t3 {
                    return true
                }
                var compound_old int = index
                var compound_value int = 1
                index = compound_old + compound_value
                continue
            }
            t3 = false
            if t3 {
                return true
            }
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return false
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
