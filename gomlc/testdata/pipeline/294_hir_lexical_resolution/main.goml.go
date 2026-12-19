package main

import (
    _goml_fmt "fmt"
    _goml_debug "runtime/debug"
    _goml_context "context"
    _goml_os "os"
    _goml_sync "sync"
)

type _goml_panic_info struct {
    value any
    message string
    stack string
}

func (info *_goml_panic_info) Error() string {
    return info.message
}

func (info *_goml_panic_info) GomlPanicValue() any {
    return info.value
}

func (info *_goml_panic_info) GomlPanicMessage() string {
    return info.message
}

func (info *_goml_panic_info) GomlPanicStack() string {
    return info.stack
}

type _goml_panic_payload interface {
    GomlPanicValue() any
    GomlPanicMessage() string
    GomlPanicStack() string
}

type _goml_task_scope_state struct {
    mu _goml_sync.Mutex
    wg _goml_sync.WaitGroup
    state int
    ctx _goml_context.Context
    cancel _goml_context.CancelFunc
    panicked bool
    panic_value any
}

var _goml_task_registry_mutex _goml_sync.Mutex = _goml_sync.Mutex{}

var _goml_task_registry map[int64]*_goml_task_scope_state = make(map[int64]*_goml_task_scope_state)

var _goml_task_next_id int64 = 1

func _goml_task_lookup(id int64) *_goml_task_scope_state {
    _goml_task_registry_mutex.Lock()
    var scope *_goml_task_scope_state = _goml_task_registry[id]
    _goml_task_registry_mutex.Unlock()
    return scope
}

func _goml_task_record_panic(scope *_goml_task_scope_state, value any) {
    scope.mu.Lock()
    if !scope.panicked {
        scope.panicked = true
        scope.panic_value = value
    }
    scope.mu.Unlock()
    scope.cancel()
}

func _goml_task_run(scope *_goml_task_scope_state, body func() struct{}) {
    defer func() {
        var recovered any = recover()
        if recovered != nil {
            _goml_task_record_panic(scope, recovered)
        }
        scope.wg.Done()
    }()
    body()
}

func _goml_runtime_std_panic_raise(message string) struct{} {
    panic(message)
}

func _goml_runtime_std_panic_catch(body func() struct{}, caught func(string, string, func() struct{}) struct{}) struct{} {
    defer func() {
        var recovered any = recover()
        if recovered != nil {
            var info *_goml_panic_info
            switch value := recovered.(type) {
            case *_goml_panic_info:
                info = value
            case _goml_panic_payload:
                info = &_goml_panic_info{
                    value: value.GomlPanicValue(),
                    message: string([]rune(value.GomlPanicMessage())),
                    stack: string([]rune(value.GomlPanicStack())),
                }
            default:
                info = &_goml_panic_info{
                    value: recovered,
                    message: string([]rune(_goml_fmt.Sprint(recovered))),
                    stack: string([]rune(string(_goml_debug.Stack()))),
                }
            }
            caught(info.message, info.stack, func() struct{} {
                panic(info)
            })
        }
    }()
    body()
    return struct{}{}
}

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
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

func _goml_runtime_std_task_scope_new(parent int64) int64 {
    var parent_context _goml_context.Context = _goml_context.Background()
    var parent_missing bool = false
    if parent != 0 {
        var parent_scope *_goml_task_scope_state = _goml_task_lookup(parent)
        if parent_scope != nil {
            parent_context = parent_scope.ctx
        } else {
            parent_missing = true
        }
    }
    var ctx _goml_context.Context
    var cancel _goml_context.CancelFunc
    ctx, cancel = _goml_context.WithCancel(parent_context)
    if parent_missing {
        cancel()
    }
    _goml_task_registry_mutex.Lock()
    var id int64 = _goml_task_next_id
    _goml_task_next_id = _goml_task_next_id + 1
    var scope *_goml_task_scope_state = &_goml_task_scope_state{
        state: 0,
        ctx: ctx,
        cancel: cancel,
    }
    _goml_task_registry[id] = scope
    _goml_task_registry_mutex.Unlock()
    return id
}

func _goml_runtime_std_task_scope_run(scope_id int64, body func() struct{}) struct{} {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    func() {
        defer func() {
            var recovered any = recover()
            if recovered != nil {
                _goml_task_record_panic(scope, recovered)
            }
        }()
        body()
    }()
    return struct{}{}
}

func _goml_runtime_std_task_scope_spawn(scope_id int64, body func() struct{}) bool {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    if scope == nil {
        panic("task scope is closed")
    }
    scope.mu.Lock()
    if scope.state != 0 {
        scope.mu.Unlock()
        panic("task scope is closed")
    }
    scope.wg.Add(1)
    scope.mu.Unlock()
    go _goml_task_run(scope, body)
    return true
}

func _goml_runtime_std_task_scope_finish(scope_id int64) struct{} {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    if scope == nil {
        return struct{}{}
    }
    scope.mu.Lock()
    if scope.state == 0 {
        scope.state = 1
    }
    scope.mu.Unlock()
    scope.wg.Wait()
    scope.cancel()
    scope.mu.Lock()
    var panicked bool = scope.panicked
    var panic_value any = scope.panic_value
    scope.state = 2
    scope.mu.Unlock()
    _goml_task_registry_mutex.Lock()
    delete(_goml_task_registry, scope_id)
    _goml_task_registry_mutex.Unlock()
    if panicked {
        panic(panic_value)
    }
    return struct{}{}
}

func array_get__2_int(arr [2]int, index int) int {
    return arr[index]
}

func array_get__3_uint8(arr [3]uint8, index int) uint8 {
    return arr[index]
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

type _goml_ref_Option__isize struct {
    value _goml_Option__isize
}

func ref__Option__isize(value _goml_Option__isize) *_goml_ref_Option__isize {
    return &_goml_ref_Option__isize{
        value: value,
    }
}

func ref_get__Option__isize(reference *_goml_ref_Option__isize) _goml_Option__isize {
    return reference.value
}

func ref_set__Option__isize(reference *_goml_ref_Option__isize, value _goml_Option__isize) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref__pkg_Option___Result___isize___std__panic__Panic struct {
    value _pkg_Option___Result___isize___std__panic__Panic
}

func ref___pkg_Option___Result___isize___std__panic__Panic(value _pkg_Option___Result___isize___std__panic__Panic) *_goml_ref__pkg_Option___Result___isize___std__panic__Panic {
    return &_goml_ref__pkg_Option___Result___isize___std__panic__Panic{
        value: value,
    }
}

func ref_get___pkg_Option___Result___isize___std__panic__Panic(reference *_goml_ref__pkg_Option___Result___isize___std__panic__Panic) _pkg_Option___Result___isize___std__panic__Panic {
    return reference.value
}

func ref_set___pkg_Option___Result___isize___std__panic__Panic(reference *_goml_ref__pkg_Option___Result___isize___std__panic__Panic, value _pkg_Option___Result___isize___std__panic__Panic) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_Tuple2_unit_bool struct {
    _0 struct{}
    _1 bool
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

type _pkg_std__internal__task__ScopeHandle struct {
    id int64
}

type _pkg_std__internal__task__CancelToken struct {
    id int64
}

type _pkg_std__panic__Panic struct {
    message string
    stack string
    rethrow func() struct{}
}

type _pkg_std__task__CancelToken struct {
    value _pkg_std__internal__task__CancelToken
}

type _pkg_std__task__Scope struct {
    handle _pkg_std__internal__task__ScopeHandle
}

type _pkg_std__task__ConcurrencyLimit struct {
    slots chan struct{}
}

type _pkg_std__task__Task___isize struct {
    result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    ready chan struct{}
}

type closure_env_main_1 struct {
    value int
}

type closure_env_main_0 struct {}

type closure_env_constructor_0 struct {}

type closure_env_store_0 struct {}

type closure_env_std_task_Scope_spawn_0 struct {
    task _pkg_std__task__Task___isize
    token _pkg_std__task__CancelToken
    body func(_pkg_std__task__CancelToken) int
}

type closure_env_std_task_run_scope_T_isize_0 struct {
    result *_goml_ref_Option__isize
    body func(_pkg_std__task__Scope) int
    handle _pkg_std__internal__task__ScopeHandle
}

type closure_env_std_task_Task_isize_run_0 struct {
    body func(_pkg_std__task__CancelToken) int
    token _pkg_std__task__CancelToken
}

type closure_env_std_panic_catch_T_isize_0 struct {
    result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    body func() int
}

type closure_env_std_panic_catch_T_isize_1 struct {
    result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
}

type _goml_Ordering uint8

type _pkg_Result___isize___std__panic__Panic interface {
    is_pkg_Result___isize___std__panic__Panic()
}

type _goml_Ok struct {
    _0 int
}

func (_ _goml_Ok) is_pkg_Result___isize___std__panic__Panic() {}

type _goml_Err struct {
    _0 _pkg_std__panic__Panic
}

func (_ _goml_Err) is_pkg_Result___isize___std__panic__Panic() {}

type _pkg_Option___Result___isize___std__panic__Panic struct {
    _p0 _pkg_Result___isize___std__panic__Panic
    _tag uint8
}

type _goml_Message__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Message__string struct {
    _p0 string
    _tag uint8
}

type _goml_Message__bool uint8

type _goml_Storage__isize__const_2 struct {
    _p0 [2]int
    _tag uint8
}

type _goml_Option__unit uint8

const (
    _goml_Option__unit_None _goml_Option__unit = 0
    _goml_Option__unit_Some _goml_Option__unit = 1
)

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var value int = 1
    var value_1 int = 2
    var value_2 int = 3
    var t0 int = value_1 + value_2
    var t48 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t48)
    var t46 string = _goml_ToString_isize_to_string(value)
    _goml_runtime_core_string_println(t46)
    var computed int = 4
    var t44 string = _goml_ToString_isize_to_string(computed)
    _goml_runtime_core_string_println(t44)
    var t42 string = _goml_ToString_isize_to_string(value)
    _goml_runtime_core_string_println(t42)
    var t1 closure_env_main_0 = closure_env_main_0{}
    var t2 func(_pkg_std__task__Scope) int = func(p0 _pkg_std__task__Scope) int {
        return closure_main_0_apply(t1, p0)
    }
    var scoped int
    var t40 _pkg_std__internal__task__ScopeHandle = std_internal_task_root_scope()
    var t41 int = std_task_run_scope_T_isize(t40, t2)
    scoped = t41
    var t38 string = _goml_ToString_isize_to_string(scoped)
    _goml_runtime_core_string_println(t38)
    var t36 string = _goml_ToString_isize_to_string(value)
    _goml_runtime_core_string_println(t36)
    var count int = 6
    var compound_old int = count
    var compound_value int = 1
    var t3 int = compound_old + compound_value
    count = t3
    var t34 string = _goml_ToString_isize_to_string(count)
    _goml_runtime_core_string_println(t34)
    var t5 [2]int = [2]int{9, 10}
    var t6 int
    var t33 int = array_get__2_int(t5, 0)
    t6 = t33
    var t31 string = _goml_ToString_isize_to_string(t6)
    _goml_runtime_core_string_println(t31)
    var t7 closure_env_constructor_0 = closure_env_constructor_0{}
    var constructor func(string) _goml_Message__string = func(p0 string) _goml_Message__string {
        return closure_constructor_0_apply(t7, p0)
    }
    var indirect _goml_Message__string = constructor("bound")
    var empty _goml_Message__bool = _goml_Message__bool(0)
    var t28 int = 11
    var t29 string = _goml_ToString_isize_to_string(t28)
    _goml_runtime_core_string_println(t29)
    switch indirect._tag {
    case 0:
    case 1:
        var t25 string = indirect._p0
        var t26 string = _goml_ToString_string_to_string(t25)
        _goml_runtime_core_string_println(t26)
    default:
        panic("non-exhaustive match")
    }
    var t8 bool
    switch empty != _goml_Message__bool(0) {
    case false:
        t8 = true
    case true:
        var t24 bool = empty == _goml_Message__bool(2)
        t8 = t24
    default:
        panic("non-exhaustive match")
    }
    var t22 string = _goml_ToString_bool_to_string(t8)
    _goml_runtime_core_string_println(t22)
    var t9 [2]int = [2]int{12, 13}
    var t10 closure_env_store_0 = closure_env_store_0{}
    var store func([2]int) _goml_Storage__isize__const_2 = func(p0 [2]int) _goml_Storage__isize__const_2 {
        return closure_store_0_apply(t10, p0)
    }
    var t11 [2]int = [2]int{14, 15}
    var indirect_store _goml_Storage__isize__const_2 = store(t11)
    var t19 int = array_get__2_int(t9, 1)
    var t20 string = _goml_ToString_isize_to_string(t19)
    _goml_runtime_core_string_println(t20)
    switch indirect_store._tag {
    case 0:
    case 1:
        var t15 [2]int = indirect_store._p0
        var t16 int = array_get__2_int(t15, 0)
        var t17 string = _goml_ToString_isize_to_string(t16)
        _goml_runtime_core_string_println(t17)
    default:
        panic("non-exhaustive match")
    }
    var narrow [3]uint8 = func(value uint8) [3]uint8 {
        var result [3]uint8
        for index := range result {
            result[index] = value
        }
        return result
    }(1)
    var t12 uint8 = array_get__3_uint8(narrow, 2)
    var t13 string = _goml_ToString_u8_to_string(t12)
    _goml_runtime_core_string_println(t13)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func std_task_run_scope_T_isize(handle _pkg_std__internal__task__ScopeHandle, body func(_pkg_std__task__Scope) int) int {
    var result *_goml_ref_Option__isize
    var t9 *_goml_ref_Option__isize = ref__Option__isize(_goml_Option__isize{
        _tag: 0,
    })
    result = t9
    var t0 closure_env_std_task_run_scope_T_isize_0 = closure_env_std_task_run_scope_T_isize_0{
        result: result,
        body: body,
        handle: handle,
    }
    var t1 func() struct{} = func() struct{} {
        return closure_std_task_run_scope_T_isize_0_apply(t0)
    }
    var t5 int64 = handle.id
    std_internal_task_scope_run(t5, t1)
    var t7 int64 = handle.id
    std_internal_task_scope_finish(t7)
    var t2 _goml_Option__isize = _goml_Ref_Option_isize_get(result)
    switch t2._tag {
    case 0:
        std_panic_raise("scope completed without a result")
        panic("unreachable")
    case 1:
        var t4 int = t2._p0
        return t4
    default:
        panic("non-exhaustive match")
    }
}

func std_internal_task_root_scope() _pkg_std__internal__task__ScopeHandle {
    var t0 int64
    var parent int64 = 0
    var t2 int64 = _goml_runtime_std_task_scope_new(parent)
    t0 = t2
    var t1 _pkg_std__internal__task__ScopeHandle = _pkg_std__internal__task__ScopeHandle{
        id: t0,
    }
    return t1
}

func std_task_Task_isize_pending() _pkg_std__task__Task___isize {
    var t0 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    var t4 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = ref___pkg_Option___Result___isize___std__panic__Panic(_pkg_Option___Result___isize___std__panic__Panic{
        _tag: 0,
    })
    t0 = t4
    var t1 chan struct{}
    var capacity int = 0
    var t3 chan struct{} = func(p0 int) chan struct{} {
        return make(chan struct{}, p0)
    }(capacity)
    t1 = t3
    var t2 _pkg_std__task__Task___isize = _pkg_std__task__Task___isize{
        result: t0,
        ready: t1,
    }
    return t2
}

func std_task_Scope_token(self _pkg_std__task__Scope) _pkg_std__task__CancelToken {
    var t0 _pkg_std__internal__task__ScopeHandle = self.handle
    var t1 _pkg_std__internal__task__CancelToken
    var t3 int64 = t0.id
    var t4 _pkg_std__internal__task__CancelToken = _pkg_std__internal__task__CancelToken{
        id: t3,
    }
    t1 = t4
    var t2 _pkg_std__task__CancelToken = _pkg_std__task__CancelToken{
        value: t1,
    }
    return t2
}

func std_internal_task_spawn(scope _pkg_std__internal__task__ScopeHandle, body func() struct{}) struct{} {
    var t0 int64 = scope.id
    _goml_runtime_std_task_scope_spawn(t0, body)
    return struct{}{}
}

func _goml_Channel_unit_recv(self chan struct{}) _goml_Option__unit {
    var t0 _goml_Tuple2_unit_bool = func(p0 chan struct{}) _goml_Tuple2_unit_bool {
        var value struct{}
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_unit_bool{
            _0: value,
            _1: ok,
        }
    }(self)
    var t2 bool = t0._1
    if t2 {
        var t3 _goml_Option__unit = _goml_Option__unit_Some
        return t3
    } else {
        return _goml_Option__unit_None
    }
}

func _goml_Ref_Option_Result_isize_std_panic_Panic_get(self *_goml_ref__pkg_Option___Result___isize___std__panic__Panic) _pkg_Option___Result___isize___std__panic__Panic {
    var t0 _pkg_Option___Result___isize___std__panic__Panic = ref_get___pkg_Option___Result___isize___std__panic__Panic(self)
    return t0
}

func std_panic_raise(message string) struct{} {
    _goml_runtime_std_panic_raise(message)
    panic("unreachable")
}

func std_panic_resume(info _pkg_std__panic__Panic) struct{} {
    var t0 func() struct{} = info.rethrow
    t0()
    panic("unreachable")
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_u8_to_string(self uint8) string {
    var t0 uint64 = uint64(uint8(self))
    var t1 string = decimal_string(t0)
    return t1
}

func std_panic_catch_T_isize(body func() int) _pkg_Result___isize___std__panic__Panic {
    var result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    var t8 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = ref___pkg_Option___Result___isize___std__panic__Panic(_pkg_Option___Result___isize___std__panic__Panic{
        _tag: 0,
    })
    result = t8
    var t0 closure_env_std_panic_catch_T_isize_0 = closure_env_std_panic_catch_T_isize_0{
        result: result,
        body: body,
    }
    var t1 func() struct{} = func() struct{} {
        return closure_std_panic_catch_T_isize_0_apply(t0)
    }
    var t2 closure_env_std_panic_catch_T_isize_1 = closure_env_std_panic_catch_T_isize_1{
        result: result,
    }
    var t3 func(string, string, func() struct{}) struct{} = func(p0 string, p1 string, p2 func() struct{}) struct{} {
        return closure_std_panic_catch_T_isize_1_apply(t2, p0, p1, p2)
    }
    _goml_runtime_std_panic_catch(t1, t3)
    var t4 _pkg_Option___Result___isize___std__panic__Panic
    var t7 _pkg_Option___Result___isize___std__panic__Panic = ref_get___pkg_Option___Result___isize___std__panic__Panic(result)
    t4 = t7
    switch t4._tag {
    case 0:
        var message string = "panic boundary returned without a result"
        _goml_runtime_std_panic_raise(message)
        panic("unreachable")
    case 1:
        var t6 _pkg_Result___isize___std__panic__Panic = t4._p0
        return t6
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Ref_Option_Result_isize_std_panic_Panic_set(self *_goml_ref__pkg_Option___Result___isize___std__panic__Panic, value _pkg_Option___Result___isize___std__panic__Panic) struct{} {
    ref_set___pkg_Option___Result___isize___std__panic__Panic(self, value)
    return struct{}{}
}

func _goml_Channel_unit_close(self chan struct{}) struct{} {
    func(p0 chan struct{}) struct{} {
        close(p0)
        return struct{}{}
    }(self)
    return struct{}{}
}

func signed_decimal_string(value int64) string {
    var t0 bool = value < 0
    if t0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        var t4 string = "-" + t3
        return t4
    } else {
        var t5 uint64 = uint64(int64(value))
        var t6 string = decimal_string(t5)
        return t6
    }
}

func std_internal_task_scope_run(scope int64, body func() struct{}) struct{} {
    _goml_runtime_std_task_scope_run(scope, body)
    return struct{}{}
}

func std_internal_task_scope_finish(scope int64) struct{} {
    _goml_runtime_std_task_scope_finish(scope)
    return struct{}{}
}

func _goml_Ref_Option_isize_get(self *_goml_ref_Option__isize) _goml_Option__isize {
    var t0 _goml_Option__isize = ref_get__Option__isize(self)
    return t0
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

func closure_main_1_apply(env closure_env_main_1, _cancel _pkg_std__task__CancelToken) int {
    var value int = env.value
    return value
}

func closure_main_0_apply(env closure_env_main_0, scope _pkg_std__task__Scope) int {
    var value int = 5
    var t0 closure_env_main_1 = closure_env_main_1{
        value: value,
    }
    var t1 func(_pkg_std__task__CancelToken) int = func(p0 _pkg_std__task__CancelToken) int {
        return closure_main_1_apply(t0, p0)
    }
    var work _pkg_std__task__Task___isize
    var task _pkg_std__task__Task___isize = std_task_Task_isize_pending()
    var token _pkg_std__task__CancelToken = std_task_Scope_token(scope)
    var t11 _pkg_std__internal__task__ScopeHandle = scope.handle
    var t12 closure_env_std_task_Scope_spawn_0 = closure_env_std_task_Scope_spawn_0{
        task: task,
        token: token,
        body: t1,
    }
    var t13 func() struct{} = func() struct{} {
        return closure_std_task_Scope_spawn_0_apply(t12)
    }
    std_internal_task_spawn(t11, t13)
    work = task
    var t2 chan struct{} = work.ready
    _goml_Channel_unit_recv(t2)
    var t4 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = work.result
    var t5 _pkg_Option___Result___isize___std__panic__Panic = _goml_Ref_Option_Result_isize_std_panic_Panic_get(t4)
    switch t5._tag {
    case 0:
        std_panic_raise("task completed without a result")
        panic("unreachable")
    case 1:
        var t7 _pkg_Result___isize___std__panic__Panic = t5._p0
        switch t7.(type) {
        case _goml_Ok:
            var t8 int = t7.(_goml_Ok)._0
            return t8
        case _goml_Err:
            var t9 _pkg_std__panic__Panic = t7.(_goml_Err)._0
            std_panic_resume(t9)
            panic("unreachable")
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func closure_constructor_0_apply(env closure_env_constructor_0, ctor_arg_ string) _goml_Message__string {
    var t0 _goml_Message__string = _goml_Message__string{
        _p0: ctor_arg_,
        _tag: 1,
    }
    return t0
}

func closure_store_0_apply(env closure_env_store_0, ctor_arg_ [2]int) _goml_Storage__isize__const_2 {
    var t0 _goml_Storage__isize__const_2 = _goml_Storage__isize__const_2{
        _p0: ctor_arg_,
        _tag: 1,
    }
    return t0
}

func closure_std_task_Scope_spawn_0_apply(env closure_env_std_task_Scope_spawn_0) struct{} {
    var task _pkg_std__task__Task___isize = env.task
    var token _pkg_std__task__CancelToken = env.token
    var body func(_pkg_std__task__CancelToken) int = env.body
    var t0 closure_env_std_task_Task_isize_run_0 = closure_env_std_task_Task_isize_run_0{
        body: body,
        token: token,
    }
    var t1 func() int = func() int {
        return closure_std_task_Task_isize_run_0_apply(t0)
    }
    var outcome _pkg_Result___isize___std__panic__Panic = std_panic_catch_T_isize(t1)
    var t2 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = task.result
    var t3 _pkg_Option___Result___isize___std__panic__Panic = _pkg_Option___Result___isize___std__panic__Panic{
        _p0: outcome,
        _tag: 1,
    }
    _goml_Ref_Option_Result_isize_std_panic_Panic_set(t2, t3)
    var t5 chan struct{} = task.ready
    _goml_Channel_unit_close(t5)
    switch outcome.(type) {
    case _goml_Err:
        var t7 _pkg_std__panic__Panic = outcome.(_goml_Err)._0
        std_panic_resume(t7)
        panic("unreachable")
    default:
        return struct{}{}
    }
}

func closure_std_task_run_scope_T_isize_0_apply(env closure_env_std_task_run_scope_T_isize_0) struct{} {
    var result *_goml_ref_Option__isize = env.result
    var body func(_pkg_std__task__Scope) int = env.body
    var handle _pkg_std__internal__task__ScopeHandle = env.handle
    var t0 _pkg_std__task__Scope = _pkg_std__task__Scope{
        handle: handle,
    }
    var t1 int = body(t0)
    var t2 _goml_Option__isize = _goml_Option__isize{
        _p0: t1,
        _tag: 1,
    }
    ref_set__Option__isize(result, t2)
    return struct{}{}
}

func closure_std_task_Task_isize_run_0_apply(env closure_env_std_task_Task_isize_run_0) int {
    var body func(_pkg_std__task__CancelToken) int = env.body
    var token _pkg_std__task__CancelToken = env.token
    var t0 int = body(token)
    return t0
}

func closure_std_panic_catch_T_isize_0_apply(env closure_env_std_panic_catch_T_isize_0) struct{} {
    var result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = env.result
    var body func() int = env.body
    var t0 int = body()
    var t1 _pkg_Result___isize___std__panic__Panic = _goml_Ok{
        _0: t0,
    }
    var t2 _pkg_Option___Result___isize___std__panic__Panic = _pkg_Option___Result___isize___std__panic__Panic{
        _p0: t1,
        _tag: 1,
    }
    ref_set___pkg_Option___Result___isize___std__panic__Panic(result, t2)
    return struct{}{}
}

func closure_std_panic_catch_T_isize_1_apply(env closure_env_std_panic_catch_T_isize_1, message string, stack string, rethrow func() struct{}) struct{} {
    var result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = env.result
    var t0 _pkg_std__panic__Panic = _pkg_std__panic__Panic{
        message: message,
        stack: stack,
        rethrow: rethrow,
    }
    var t1 _pkg_Result___isize___std__panic__Panic = _goml_Err{
        _0: t0,
    }
    var t2 _pkg_Option___Result___isize___std__panic__Panic = _pkg_Option___Result___isize___std__panic__Panic{
        _p0: t1,
        _tag: 1,
    }
    ref_set___pkg_Option___Result___isize___std__panic__Panic(result, t2)
    return struct{}{}
}

func main() {
    main0()
}
