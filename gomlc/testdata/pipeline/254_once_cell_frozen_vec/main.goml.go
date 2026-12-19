package main

import (
    _goml_os "os"
    _goml_sync "sync"
    _goml_runtime_pkg "runtime"
)

func _goml_once_cell_goroutine_id() uint64 {
    var buffer []uint8 = make([]uint8, 64)
    var length int = _goml_runtime_pkg.Stack(buffer, false)
    var index int = 10
    var result uint64 = 0
    for {
        if index >= length {
            break
        }
        if buffer[index] < 48 || buffer[index] > 57 {
            break
        }
        result = result * 10 + uint64(buffer[index] - 48)
        index = index + 1
    }
    return result
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

func once_cell_new__OnceCell__FrozenVec__isize() *_goml_OnceCell__FrozenVec__isize {
    var cell *_goml_OnceCell__FrozenVec__isize = &_goml_OnceCell__FrozenVec__isize{}
    cell.cond = _goml_sync.NewCond(&cell.mutex)
    return cell
}

func once_cell_get_or_init__OnceCell__FrozenVec__isize(cell *_goml_OnceCell__FrozenVec__isize, init func() _goml_FrozenVec__isize) _goml_FrozenVec__isize {
    cell.mutex.Lock()
    for {
        if cell.state == 2 {
            cell.mutex.Unlock()
            return cell.value
        }
        var goroutine uint64 = _goml_once_cell_goroutine_id()
        if cell.state == 1 {
            if cell.owner == goroutine {
                cell.mutex.Unlock()
                panic("recursive OnceCell initialization: " + cell.name)
            }
            cell.cond.Wait()
            continue
        }
        cell.state = 1
        cell.owner = goroutine
        cell.mutex.Unlock()
        var completed bool = false
        defer func() {
            if !completed {
                cell.mutex.Lock()
                cell.state = 0
                cell.owner = 0
                cell.cond.Broadcast()
                cell.mutex.Unlock()
            }
        }()
        var initialized _goml_FrozenVec__isize = init()
        cell.mutex.Lock()
        cell.value = initialized
        cell.state = 2
        cell.owner = 0
        cell.cond.Broadcast()
        completed = true
        cell.mutex.Unlock()
        return initialized
    }
}

type _goml_vec_int struct {
    items []int
}

func vec_with_capacity__int(capacity int) *_goml_vec_int {
    return &_goml_vec_int{
        items: make([]int, 0, capacity),
    }
}

func vec_push__int(vec *_goml_vec_int, elem int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_set__int(vec *_goml_vec_int, index int, value int) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_with_capacity__uint8(capacity int) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: make([]uint8, 0, capacity),
    }
}

func vec_push__uint8(vec *_goml_vec_uint8, elem uint8) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__uint8(vec *_goml_vec_uint8, index int) uint8 {
    return vec.items[index]
}

func vec_len__uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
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

type closure_env_values_0 struct {}

type _goml_FrozenVec__isize struct {
    values *_goml_vec_int
}

type _goml_OnceCell__FrozenVec__isize struct {
    mutex _goml_sync.Mutex
    cond *_goml_sync.Cond
    state int
    owner uint64
    value _goml_FrozenVec__isize
    name string
}

type _goml_Ordering uint8

var _goml_VALUES *_goml_OnceCell__FrozenVec__isize = func() *_goml_OnceCell__FrozenVec__isize {
    var cell *_goml_OnceCell__FrozenVec__isize = once_cell_new__OnceCell__FrozenVec__isize()
    cell.name = "VALUES"
    return cell
}()

func main0() struct{} {
    var frozen _goml_FrozenVec__isize
    var t27 closure_env_values_0 = closure_env_values_0{}
    var t28 func() _goml_FrozenVec__isize = func() _goml_FrozenVec__isize {
        return closure_values_0_apply(t27)
    }
    var t29 _goml_FrozenVec__isize = _goml_OnceCell_FrozenVec_isize_get_or_init(_goml_VALUES, t28)
    frozen = t29
    var copy_ *_goml_vec_int
    var t25 *_goml_vec_int = frozen.values
    var t26 *_goml_vec_int = _goml_Vec_isize_copy(t25)
    copy_ = t26
    var index_3 int = 0
    var elem int = 9
    vec_set__int(copy_, index_3, elem)
    var t0 int
    var index_2 int = 0
    var t22 *_goml_vec_int = frozen.values
    var t23 int = vec_get__int(t22, index_2)
    t0 = t23
    var t1 string
    var t21 string = __goml_builtin_int_to_string(t0)
    t1 = t21
    var t19 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t19)
    var t2 int
    var index_1 int = 0
    var t18 int = vec_get__int(copy_, index_1)
    t2 = t18
    var t3 string
    var t17 string = __goml_builtin_int_to_string(t2)
    t3 = t17
    var t15 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t15)
    var t4 _goml_FrozenVec__isize
    var t12 closure_env_values_0 = closure_env_values_0{}
    var t13 func() _goml_FrozenVec__isize = func() _goml_FrozenVec__isize {
        return closure_values_0_apply(t12)
    }
    var t14 _goml_FrozenVec__isize = _goml_OnceCell_FrozenVec_isize_get_or_init(_goml_VALUES, t13)
    t4 = t14
    var t5 int
    var index int = 1
    var t10 *_goml_vec_int = t4.values
    var t11 int = vec_get__int(t10, index)
    t5 = t11
    var t6 string
    var t9 string = __goml_builtin_int_to_string(t5)
    t6 = t9
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func _goml_OnceCell_FrozenVec_isize_get_or_init(self *_goml_OnceCell__FrozenVec__isize, _goml_user_init func() _goml_FrozenVec__isize) _goml_FrozenVec__isize {
    var t0 _goml_FrozenVec__isize = once_cell_get_or_init__OnceCell__FrozenVec__isize(self, _goml_user_init)
    return t0
}

func _goml_Vec_isize_copy(self *_goml_vec_int) *_goml_vec_int {
    var t0 int
    var t9 int = vec_len__int(self)
    t0 = t9
    var result *_goml_vec_int
    var t8 *_goml_vec_int = vec_with_capacity__int(t0)
    result = t8
    var index int = 0
    Loop_loop0:
    for {
        var t1 int
        var t7 int = vec_len__int(self)
        t1 = t7
        var t2 bool = index < t1
        if t2 {
            var t3 int = vec_get__int(self, index)
            vec_push__int(result, t3)
            var compound_old int = index
            var compound_value int = 1
            var t4 int = compound_old + compound_value
            index = t4
            continue
        } else {
            break Loop_loop0
        }
    }
    return result
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    var t1 bool = t0 < 0
    if t1 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        var t5 string = "-" + t4
        return t5
    } else {
        var t6 uint64 = uint64(int64(t0))
        var t7 string = decimal_string(t6)
        return t7
    }
}

func decimal_string(value uint64) string {
    var t0 bool = value == 0
    if t0 {
        return "0"
    } else {}
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    Loop_loop0:
    for {
        var t16 bool = remaining > 0
        if t16 {
            var t17 uint64 = remaining % 10
            var t18 uint8 = uint8(uint64(t17))
            var t19 uint8 = t18 + 48
            vec_push__uint8(reversed, t19)
            var compound_old_1 uint64 = remaining
            var compound_value_1 uint64 = 10
            var t20 uint64 = compound_old_1 / compound_value_1
            remaining = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t15 int = vec_len__uint8(reversed)
    t1 = t15
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int
        var t14 int = vec_len__uint8(reversed)
        t4 = t14
        var t5 bool = offset < t4
        if t5 {
            var t6 int
            var t13 int = vec_len__uint8(reversed)
            t6 = t13
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            var t10 int = compound_old + compound_value
            offset = t10
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t3 string = t2._1
    return t3
}

func closure_values_0_apply(env closure_env_values_0) _goml_FrozenVec__isize {
    var t0 [3]int = [3]int{1, 2, 3}
    var t1 *_goml_vec_int = func(values [3]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [3]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var t2 *_goml_vec_int = _goml_Vec_isize_copy(t1)
    var t3 _goml_FrozenVec__isize = _goml_FrozenVec__isize{
        values: t2,
    }
    return t3
}

func main() {
    main0()
}
