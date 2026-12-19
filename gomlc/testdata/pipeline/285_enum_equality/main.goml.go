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

type _goml_vec_E struct {
    items []_goml_E
}

func vec_get__E(vec *_goml_vec_E, index int) _goml_E {
    return vec.items[index]
}

func vec_len__E(vec *_goml_vec_E) int {
    return int(len(vec.items))
}

type _goml_vec_TFunc2_E_E_ret_bool struct {
    items []func(_goml_E, _goml_E) bool
}

func vec_get__TFunc2_E_E_ret_bool(vec *_goml_vec_TFunc2_E_E_ret_bool, index int) func(_goml_E, _goml_E) bool {
    return vec.items[index]
}

func vec_len__TFunc2_E_E_ret_bool(vec *_goml_vec_TFunc2_E_E_ret_bool) int {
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

type _goml_Ordering uint8

type _goml_E uint8

const (
    _goml_A _goml_E = 0
    _goml_B _goml_E = 1
    _goml_C _goml_E = 2
)

func same(a _goml_E, b _goml_E) bool {
    if a <= _goml_C {
        return b == a
    } else {
        panic("non-exhaustive match")
    }
}

func same_reversed(a _goml_E, b _goml_E) bool {
    if b <= _goml_C {
        return a == b
    } else {
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 [3]_goml_E = [3]_goml_E{_goml_A, _goml_B, _goml_C}
    var values *_goml_vec_E = func(values [3]_goml_E) *_goml_vec_E {
        var storage struct {
            vector _goml_vec_E
            values [3]_goml_E
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var t1 [2]func(_goml_E, _goml_E) bool = [2]func(_goml_E, _goml_E) bool{same, same_reversed}
    var functions *_goml_vec_TFunc2_E_E_ret_bool = func(values [2]func(_goml_E, _goml_E) bool) *_goml_vec_TFunc2_E_E_ret_bool {
        var storage struct {
            vector _goml_vec_TFunc2_E_E_ret_bool
            values [2]func(_goml_E, _goml_E) bool
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t1)
    var for_limit int = vec_len__E(values)
    var for_index int = 0
    Loop_loop0:
    for {
        var t2 bool = for_index < for_limit
        if t2 {
            var for_item _goml_E = vec_get__E(values, for_index)
            var t3 int = for_index + 1
            for_index = t3
            var for_limit_1 int = vec_len__E(values)
            var for_index_1 int = 0
            Loop_loop1:
            for {
                var t4 bool = for_index_1 < for_limit_1
                if t4 {
                    var for_item_1 _goml_E = vec_get__E(values, for_index_1)
                    var t5 int = for_index_1 + 1
                    for_index_1 = t5
                    var for_limit_2 int = vec_len__TFunc2_E_E_ret_bool(functions)
                    var for_index_2 int = 0
                    Loop_loop2:
                    for {
                        var t6 bool = for_index_2 < for_limit_2
                        if t6 {
                            var for_item_2 func(_goml_E, _goml_E) bool = vec_get__TFunc2_E_E_ret_bool(functions, for_index_2)
                            var t7 int = for_index_2 + 1
                            for_index_2 = t7
                            var t8 bool = for_item_2(for_item, for_item_1)
                            var t9 string = _goml_ToString_bool_to_string(t8)
                            _goml_runtime_core_string_println(t9)
                            continue
                        } else {
                            break Loop_loop2
                        }
                    }
                    continue
                } else {
                    break Loop_loop1
                }
            }
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
