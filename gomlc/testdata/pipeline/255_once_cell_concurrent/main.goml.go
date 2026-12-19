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

func once_cell_new__OnceCell__isize() *_goml_OnceCell__isize {
    var cell *_goml_OnceCell__isize = &_goml_OnceCell__isize{}
    cell.cond = _goml_sync.NewCond(&cell.mutex)
    return cell
}

func once_cell_get_or_init__OnceCell__isize(cell *_goml_OnceCell__isize, init func() int) int {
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
        var initialized int = init()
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

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_Tuple2_int_bool struct {
    _0 int
    _1 bool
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

type closure_env_main_1 struct {}

type closure_env_main_0 struct {
    results chan int
}

type closure_env_main_3 struct {}

type closure_env_main_2 struct {
    results chan int
}

type _goml_OnceCell__isize struct {
    mutex _goml_sync.Mutex
    cond *_goml_sync.Cond
    state int
    owner uint64
    value int
    name string
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

var _goml_VALUE *_goml_OnceCell__isize = func() *_goml_OnceCell__isize {
    var cell *_goml_OnceCell__isize = once_cell_new__OnceCell__isize()
    cell.name = "VALUE"
    return cell
}()

func main0() struct{} {
    var results chan int
    var capacity int = 2
    var t21 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    results = t21
    var t0 closure_env_main_0 = closure_env_main_0{
        results: results,
    }
    var t1 func() struct{} = func() struct{} {
        return closure_main_0_apply(t0)
    }
    go t1()
    var t2 closure_env_main_2 = closure_env_main_2{
        results: results,
    }
    var t3 func() struct{} = func() struct{} {
        return closure_main_2_apply(t2)
    }
    go t3()
    var t4 _goml_Option__isize
    var t17 _goml_Tuple2_int_bool = func(p0 chan int) _goml_Tuple2_int_bool {
        var value int
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_int_bool{
            _0: value,
            _1: ok,
        }
    }(results)
    var t18 int = t17._0
    var t19 bool = t17._1
    if t19 {
        var t20 _goml_Option__isize = _goml_Option__isize{
            _p0: t18,
            _tag: 1,
        }
        t4 = t20
    } else {
        t4 = _goml_Option__isize{
            _tag: 0,
        }
    }
    var first int
    var fallback_1 int = 0
    switch t4._tag {
    case 0:
        first = fallback_1
    case 1:
        var t16 int = t4._p0
        first = t16
    default:
        panic("non-exhaustive match")
    }
    var t5 _goml_Option__isize
    var t12 _goml_Tuple2_int_bool = func(p0 chan int) _goml_Tuple2_int_bool {
        var value int
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_int_bool{
            _0: value,
            _1: ok,
        }
    }(results)
    var t13 int = t12._0
    var t14 bool = t12._1
    if t14 {
        var t15 _goml_Option__isize = _goml_Option__isize{
            _p0: t13,
            _tag: 1,
        }
        t5 = t15
    } else {
        t5 = _goml_Option__isize{
            _tag: 0,
        }
    }
    var second int
    var fallback int = 0
    switch t5._tag {
    case 0:
        second = fallback
    case 1:
        var t11 int = t5._p0
        second = t11
    default:
        panic("non-exhaustive match")
    }
    var t6 bool = first == second
    var t7 string
    var t10 string = _goml_runtime_core_bool_to_string(t6)
    t7 = t10
    var t8 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t8)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func closure_main_1_apply(env closure_env_main_1) int {
    return 41
}

func closure_main_0_apply(env closure_env_main_0) struct{} {
    var results chan int = env.results
    var t0 closure_env_main_1 = closure_env_main_1{}
    var t1 func() int = func() int {
        return closure_main_1_apply(t0)
    }
    var t2 int
    var t4 int = once_cell_get_or_init__OnceCell__isize(_goml_VALUE, t1)
    t2 = t4
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(results, t2)
    return struct{}{}
}

func closure_main_3_apply(env closure_env_main_3) int {
    return 42
}

func closure_main_2_apply(env closure_env_main_2) struct{} {
    var results chan int = env.results
    var t0 closure_env_main_3 = closure_env_main_3{}
    var t1 func() int = func() int {
        return closure_main_3_apply(t0)
    }
    var t2 int
    var t4 int = once_cell_get_or_init__OnceCell__isize(_goml_VALUE, t1)
    t2 = t4
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(results, t2)
    return struct{}{}
}

func main() {
    main0()
}
