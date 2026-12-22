package main

import (
    _goml_errors "errors"
    _goml_io "io"
    _goml_os "os"
    _goml_syscall "syscall"
)

func _goml_runtime_error_kind(err error) int {
    if _goml_os.IsNotExist(err) {
        return 1
    }
    if _goml_os.IsPermission(err) {
        return 2
    }
    if _goml_os.IsExist(err) {
        return 3
    }
    if _goml_os.IsTimeout(err) {
        return 6
    }
    if _goml_errors.Is(err, _goml_syscall.EINVAL) {
        return 4
    }
    if _goml_errors.Is(err, _goml_syscall.ENAMETOOLONG) {
        return 4
    }
    if _goml_errors.Is(err, _goml_syscall.EINTR) {
        return 7
    }
    if _goml_errors.Is(err, _goml_io.ErrUnexpectedEOF) {
        return 8
    }
    if _goml_errors.Is(err, _goml_io.EOF) {
        return 8
    }
    if _goml_errors.Is(err, _goml_io.ErrShortWrite) {
        return 9
    }
    if _goml_errors.Is(err, _goml_syscall.EPIPE) {
        return 10
    }
    if _goml_errors.Is(err, _goml_syscall.EAGAIN) {
        return 11
    }
    return 0
}

func _goml_runtime_error_raw_code(err error) (bool, int) {
    switch host_error := err.(type) {
    case *_goml_os.PathError:
        switch errno := host_error.Err.(type) {
        case _goml_syscall.Errno:
            return true, int(errno)
        }
    case *_goml_os.LinkError:
        switch errno := host_error.Err.(type) {
        case _goml_syscall.Errno:
            return true, int(errno)
        }
    case *_goml_os.SyscallError:
        switch errno := host_error.Err.(type) {
        case _goml_syscall.Errno:
            return true, int(errno)
        }
    }
    return false, 0
}

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_to_bytes(s string) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: []byte(s),
    }
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
    }
}

func _goml_runtime_std_fs_read_bytes_v2(path string) _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string {
    var data []uint8
    var err error
    var has_raw_code bool
    var raw_code int
    data, err = _goml_os.ReadFile(path)
    if err != nil {
        has_raw_code, raw_code = _goml_runtime_error_raw_code(err)
        return _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string{
            _0: false,
            _1: &_goml_vec_uint8{
                items: nil,
            },
            _2: _goml_runtime_error_kind(err),
            _3: has_raw_code,
            _4: raw_code,
            _5: err.Error(),
        }
    }
    return _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string{
        _0: true,
        _1: &_goml_vec_uint8{
            items: data,
        },
        _2: 0,
        _3: false,
        _4: 0,
        _5: "",
    }
}

func _goml_runtime_std_fs_write_bytes_v2(path string, data *_goml_vec_uint8) _goml_Tuple5_bool_int_bool_int_string {
    var has_raw_code bool
    var raw_code int
    var err error = _goml_os.WriteFile(path, data.items, 0644)
    if err != nil {
        has_raw_code, raw_code = _goml_runtime_error_raw_code(err)
        return _goml_Tuple5_bool_int_bool_int_string{
            _0: false,
            _1: _goml_runtime_error_kind(err),
            _2: has_raw_code,
            _3: raw_code,
            _4: err.Error(),
        }
    }
    return _goml_Tuple5_bool_int_bool_int_string{
        _0: true,
        _1: 0,
        _2: false,
        _3: 0,
        _4: "",
    }
}

func _goml_runtime_std_fs_file_exists(path string) bool {
    var err error
    _, err = _goml_os.Stat(path)
    return err == nil
}

func _goml_runtime_std_fs_read_dir_v2(path string) _goml_Tuple6_bool_10Vec_string_int_bool_int_string {
    var entries []_goml_os.DirEntry
    var err error
    var has_raw_code bool
    var raw_code int
    entries, err = _goml_os.ReadDir(path)
    if err != nil {
        has_raw_code, raw_code = _goml_runtime_error_raw_code(err)
        return _goml_Tuple6_bool_10Vec_string_int_bool_int_string{
            _0: false,
            _1: &_goml_vec_string{
                items: nil,
            },
            _2: _goml_runtime_error_kind(err),
            _3: has_raw_code,
            _4: raw_code,
            _5: err.Error(),
        }
    }
    var names []string
    var i int = 0
    for {
        if i >= int(len(entries)) {
            break
        }
        var entry _goml_os.DirEntry = entries[i]
        names = append(names, entry.Name())
        i = i + 1
    }
    return _goml_Tuple6_bool_10Vec_string_int_bool_int_string{
        _0: true,
        _1: &_goml_vec_string{
            items: names,
        },
        _2: 0,
        _3: false,
        _4: 0,
        _5: "",
    }
}

func _goml_runtime_std_io_println(value string) struct{} {
    _goml_os.Stdout.WriteString(value + "\n")
    return struct{}{}
}

type _goml_vec_string struct {
    items []string
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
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

type _goml_vec_int struct {
    items []int
}

type _goml_vec_uint64 struct {
    items []uint64
}

type _goml_vec__pkg_std__path__slash__Token struct {
    items []_pkg_std__path__slash__Token
}

type _goml_vec_Tuple2_char_char struct {
    items []_goml_Tuple2_char_char
}

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref__pkg_Option___std__utf8__Utf8Error struct {
    value _pkg_Option___std__utf8__Utf8Error
}

type _goml_ref_bool struct {
    value bool
}

type _goml_ref_string struct {
    value string
}

type _goml_ref_Option__isize struct {
    value _goml_Option__isize
}

type _goml_entry_string__pkg_std__collections__Symbol struct {
    active bool
    key string
    value _pkg_std__collections__Symbol
}

type _goml_map_string__pkg_std__collections__Symbol struct {
    indices map[string]int
    entries []_goml_entry_string__pkg_std__collections__Symbol
    membershipVersion uint64
    len int
}

type _goml_option__pkg_std__collections__Symbol interface {
    is_goml_option__pkg_std__collections__Symbol()
}

type _goml_some__pkg_std__collections__Symbol struct {
    _0 _pkg_std__collections__Symbol
}

func (_ _goml_some__pkg_std__collections__Symbol) is_goml_option__pkg_std__collections__Symbol() {}

type _goml_none__pkg_std__collections__Symbol struct {}

func (_ _goml_none__pkg_std__collections__Symbol) is_goml_option__pkg_std__collections__Symbol() {}

type _goml_Tuple5_bool_int_bool_int_string struct {
    _0 bool
    _1 int
    _2 bool
    _3 int
    _4 string
}

type _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string struct {
    _0 bool
    _1 *_goml_vec_uint8
    _2 int
    _3 bool
    _4 int
    _5 string
}

type _goml_Tuple6_bool_10Vec_string_int_bool_int_string struct {
    _0 bool
    _1 *_goml_vec_string
    _2 int
    _3 bool
    _4 int
    _5 string
}

type _goml_Tuple2_char_int struct {
    _0 rune
    _1 int
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
}

type _goml_Tuple2_char_char struct {
    _0 rune
    _1 rune
}

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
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

type _pkg_std__unicode__Range struct {
    low uint32
    high uint32
    stride uint32
}

type _pkg_std__unicode__RangeTable struct {
    data string
}

type _pkg_std__unicode__CaseMapping struct {
    from rune
    upper rune
    lower rune
    title rune
}

type _pkg_std__unicode__SpecialCase struct {
    data string
}

type _pkg_std__bytes__BoundsError struct {
    offset_value int
    needed_value int
    length_value int
}

type _pkg_std__bytes__Builder struct {
    values *_goml_vec_uint8
}

type _pkg_std__bytes__Bytes struct {
    values *_goml_vec_uint8
}

type _pkg_std__bytes__FrozenBytes struct {
    values _goml_FrozenVec__u8
    offset int
    length int
}

type _pkg_std__bytes__Finder struct {
    pattern *_goml_vec_uint8
    fallback *_goml_vec_int
}

type _pkg_std__collections__BitSet struct {
    words *_goml_vec_uint64
    len *_goml_ref_int
}

type _pkg_std__collections__Symbol struct {
    index int
}

type _pkg_std__collections__Interner struct {
    symbols *_goml_map_string__pkg_std__collections__Symbol
    values *_goml_vec_string
}

type _pkg_std__utf8__Utf8Error struct {
    valid_up_to_value int
    error_length_value _goml_Option__isize
}

type _pkg_std__utf8__Decoder struct {
    pending *_goml_vec_uint8
    offset *_goml_ref_int
    failure *_goml_ref__pkg_Option___std__utf8__Utf8Error
    finished *_goml_ref_bool
}

type _pkg_std__io__ErrorDetails struct {
    kind_value _pkg_std__io__ErrorKind
    operation_value string
    context_value _goml_Option__string
    raw_os_code_value _goml_Option__isize
    message_value string
}

type _pkg_std__io__Error struct {
    details _pkg_std__io__ErrorDetails
}

type _pkg_std__io__TransferError struct {
    transferred_value uint
    error_value _pkg_std__io__Error
}

type _pkg_std__io__Cursor struct {
    data _pkg_std__bytes__Bytes
    offset *_goml_ref_int
    limit int
}

type _pkg_std__io__Discard struct {}

type _pkg_std__io__PeekError struct {
    available_value []uint8
    error_value _pkg_std__io__Error
}

type _pkg_std__io__Stdout struct {}

type _pkg_std__io__Stderr struct {}

type _pkg_std__io__Stdin struct {}

type _pkg_std__io__StringReader struct {
    value *_goml_ref_string
    offset *_goml_ref_int
    previous_char *_goml_ref_Option__isize
}

type _pkg_std__io__CopyError struct {
    read_value uint64
    written_value uint64
    cause _pkg_std__io__Error
}

type _pkg_std__io__ReadFragment struct {
    bytes_value []uint8
    end_value _pkg_std__io__FragmentEnd
    consumed_value int
}

type _pkg_std__io__FragmentError struct {
    bytes_value []uint8
    error_value _pkg_std__io__Error
}

type _pkg_std__io__PipePacket struct {
    input []uint8
    consumed int
    reply chan _pkg_Result___isize___std__io__TransferError
}

type _pkg_std__io__PipeState struct {
    read_closed _pkg_Option___std__io__Error
    write_closed _pkg_Option___Option___std__io__Error
    active _pkg_Option___std__io__PipePacket
    changed chan struct{}
}

type _pkg_std__io__PipeReader struct {
    state chan _pkg_std__io__PipeState
}

type _pkg_std__io__PipeWriter struct {
    state chan _pkg_std__io__PipeState
}

type _pkg_std__path__slash__Pattern struct {
    tokens *_goml_vec__pkg_std__path__slash__Token
}

type _pkg_std__fs__Error struct {
    details _pkg_std__io__ErrorDetails
}

type _pkg_std__fs__Permissions struct {
    mode_value uint32
}

type _pkg_std__fs__Metadata struct {
    mode_value _pkg_std__fs__FileMode
    length_value int64
    modified_unix_nanoseconds_value int64
}

type _pkg_std__fs__DirEntry struct {
    name_value string
    path_value string
    file_type_value _pkg_std__fs__FileType
}

type _pkg_std__fs__DirectoryWork struct {
    remaining *_goml_ref_int
}

type _pkg_std__fs__WalkLimits struct {
    max_depth int
    max_directory_entries int
    max_directories int
    max_work int
}

type _pkg_std__fs__GlobLimits struct {
    max_pattern_chars int
    max_components int
    max_directory_entries int
    max_directories int
    max_match_calls int
    max_matches int
    max_work int
}

type _pkg_std__fs__GlobError struct {
    matches_value *_goml_vec_string
    cause_value _pkg_std__fs__GlobCause
}

type _pkg_std__fs__GlobComponent struct {
    pattern _pkg_std__path__slash__Pattern
    chars int
    literal _goml_Option__string
}

type _pkg_std__fs__ModeFlags struct {
    set_uid bool
    set_gid bool
    sticky bool
    append_only bool
    exclusive bool
    temporary bool
}

type _pkg_std__fs__FileMode struct {
    kind_value _pkg_std__fs__NodeKind
    permissions_value _pkg_std__fs__Permissions
    flags_value _pkg_Option___std__fs__ModeFlags
}

type _pkg_std__fs__SnapshotEntry struct {
    name_value string
    metadata_value _pkg_std__fs__Metadata
}

type _pkg_std__fs__MetadataFormatBuffer struct {
    output _pkg_std__bytes__Bytes
    limit int
    operation string
    name _goml_Option__string
}

type _goml_FnIterator__u8 struct {
    next_fn func() _goml_Option__u8
}

type closure_env_std_fs_read_file_structured_0 struct {
    path string
}

type closure_env_Slice_u8_iter_0 struct {
    index *_goml_ref_int
    len int
    self []uint8
}

type _goml_FrozenVec__u8 struct {
    values *_goml_vec_uint8
}

type _goml_Ordering uint8

type _pkg_std__unicode__TableError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__unicode__Case uint8

type _pkg_std__bytes__TransformError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__collections__SequenceError interface {
    is_pkg_std__collections__SequenceError()
}

type _pkg_std__collections__SequenceError_InvalidRange struct {
    _0 int
    _1 int
    _2 int
}

func (_ _pkg_std__collections__SequenceError_InvalidRange) is_pkg_std__collections__SequenceError() {}

type _pkg_std__collections__SequenceError_InvalidCount struct {
    _0 int
}

func (_ _pkg_std__collections__SequenceError_InvalidCount) is_pkg_std__collections__SequenceError() {}

type _pkg_std__collections__SequenceError_LengthOverflow struct {}

func (_ _pkg_std__collections__SequenceError_LengthOverflow) is_pkg_std__collections__SequenceError() {}

type _pkg_std__collections__IndexMapProbe struct {
    _p0 int
    _p1 int
    _tag uint8
}

type _pkg_std__utf8__Prefix struct {
    _p1 int
    _p0 rune
    _tag uint8
}

type _pkg_std__utf8__DecoderError interface {
    is_pkg_std__utf8__DecoderError()
}

type _goml_InvalidUtf8 struct {
    _0 _pkg_std__utf8__Utf8Error
}

func (_ _goml_InvalidUtf8) is_pkg_std__utf8__DecoderError() {}

type _goml_Finished struct {}

func (_ _goml_Finished) is_pkg_std__utf8__DecoderError() {}

type _goml_OffsetOverflow struct {}

func (_ _goml_OffsetOverflow) is_pkg_std__utf8__DecoderError() {}

type _pkg_std__io__ErrorKind uint8

const (
    _goml_NotFound _pkg_std__io__ErrorKind = 0
    _goml_PermissionDenied _pkg_std__io__ErrorKind = 1
    _goml_AlreadyExists _pkg_std__io__ErrorKind = 2
    _goml_InvalidInput _pkg_std__io__ErrorKind = 3
    _goml_InvalidData _pkg_std__io__ErrorKind = 4
    _goml_TimedOut _pkg_std__io__ErrorKind = 5
    _goml_Interrupted _pkg_std__io__ErrorKind = 6
    _goml_UnexpectedEof _pkg_std__io__ErrorKind = 7
    _goml_WriteZero _pkg_std__io__ErrorKind = 8
    _goml_BrokenPipe _pkg_std__io__ErrorKind = 9
    _goml_WouldBlock _pkg_std__io__ErrorKind = 10
    _goml_Unsupported _pkg_std__io__ErrorKind = 11
    _pkg_std__io__ErrorKind_Other _pkg_std__io__ErrorKind = 12
)

type _pkg_std__io__ScanStep interface {
    is_pkg_std__io__ScanStep()
}

type _goml_More struct {
    _0 int
}

func (_ _goml_More) is_pkg_std__io__ScanStep() {}

type _goml_Token struct {
    _0 int
    _1 int
    _2 int
}

func (_ _goml_Token) is_pkg_std__io__ScanStep() {}

type _goml_Emit struct {
    _0 int
    _1 _pkg_std__bytes__Bytes
}

func (_ _goml_Emit) is_pkg_std__io__ScanStep() {}

type _goml_Final struct {
    _0 _goml_Option__tuple_isize_and_isize
}

func (_ _goml_Final) is_pkg_std__io__ScanStep() {}

type _pkg_std__io__SeekFrom struct {
    _p0 int
    _tag uint8
}

type _pkg_std__io__FragmentEnd uint8

type _pkg_std__path__slash__MatchError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__path__slash__Token struct {
    _p1 *_goml_vec_Tuple2_char_char
    _p0 rune
    _p2 bool
    _tag uint8
}

type _pkg_std__fs__FileType uint8

type _pkg_std__fs__WalkControl uint8

type _pkg_std__fs__GlobCause interface {
    is_pkg_std__fs__GlobCause()
}

type _goml_FileSystem struct {
    _0 _pkg_std__fs__Error
}

func (_ _goml_FileSystem) is_pkg_std__fs__GlobCause() {}

type _goml_Pattern struct {
    _0 int
    _1 _pkg_std__path__slash__MatchError
}

func (_ _goml_Pattern) is_pkg_std__fs__GlobCause() {}

type _pkg_std__fs__NodeKind uint8

type _pkg_Result___unit___std__fs__Error interface {
    is_pkg_Result___unit___std__fs__Error()
}

type _pkg_Result___unit___std__fs__Error_Ok struct {
    _0 struct{}
}

func (_ _pkg_Result___unit___std__fs__Error_Ok) is_pkg_Result___unit___std__fs__Error() {}

type _pkg_Result___unit___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___unit___std__fs__Error_Err) is_pkg_Result___unit___std__fs__Error() {}

type _pkg_Result___string___std__fs__Error interface {
    is_pkg_Result___string___std__fs__Error()
}

type _pkg_Result___string___std__fs__Error_Ok struct {
    _0 string
}

func (_ _pkg_Result___string___std__fs__Error_Ok) is_pkg_Result___string___std__fs__Error() {}

type _pkg_Result___string___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___string___std__fs__Error_Err) is_pkg_Result___string___std__fs__Error() {}

type _pkg_Result___Vec_of_string_end___std__fs__Error interface {
    is_pkg_Result___Vec_of_string_end___std__fs__Error()
}

type _pkg_Result___Vec_of_string_end___std__fs__Error_Ok struct {
    _0 *_goml_vec_string
}

func (_ _pkg_Result___Vec_of_string_end___std__fs__Error_Ok) is_pkg_Result___Vec_of_string_end___std__fs__Error() {}

type _pkg_Result___Vec_of_string_end___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___Vec_of_string_end___std__fs__Error_Err) is_pkg_Result___Vec_of_string_end___std__fs__Error() {}

type _pkg_Result___std__bytes__Bytes___std__fs__Error interface {
    is_pkg_Result___std__bytes__Bytes___std__fs__Error()
}

type _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok struct {
    _0 _pkg_std__bytes__Bytes
}

func (_ _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok) is_pkg_Result___std__bytes__Bytes___std__fs__Error() {}

type _pkg_Result___std__bytes__Bytes___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___std__bytes__Bytes___std__fs__Error_Err) is_pkg_Result___std__bytes__Bytes___std__fs__Error() {}

type _pkg_Result___string___std__utf8__Utf8Error struct {
    _p1 _pkg_std__utf8__Utf8Error
    _p0 string
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__tuple_char_and_isize struct {
    _p0 _goml_Tuple2_char_int
    _tag uint8
}

type _pkg_Result___unit___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
    _tag uint8
}

type _goml_Option__u8 uint16

type _goml_Option__char uint64

type _goml_Option__tuple_isize_and_isize struct {
    _p0 _goml_Tuple2_int_int
    _tag uint8
}

type _pkg_Option___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
    _tag uint8
}

type _pkg_Result___isize___std__io__TransferError interface {
    is_pkg_Result___isize___std__io__TransferError()
}

type _pkg_Result___isize___std__io__TransferError_Ok struct {
    _0 int
}

func (_ _pkg_Result___isize___std__io__TransferError_Ok) is_pkg_Result___isize___std__io__TransferError() {}

type _pkg_Result___isize___std__io__TransferError_Err struct {
    _0 _pkg_std__io__TransferError
}

func (_ _pkg_Result___isize___std__io__TransferError_Err) is_pkg_Result___isize___std__io__TransferError() {}

type _pkg_Option___std__io__Error interface {
    is_pkg_Option___std__io__Error()
}

type _pkg_Option___std__io__Error_None struct {}

func (_ _pkg_Option___std__io__Error_None) is_pkg_Option___std__io__Error() {}

type _pkg_Option___std__io__Error_Some struct {
    _0 _pkg_std__io__Error
}

func (_ _pkg_Option___std__io__Error_Some) is_pkg_Option___std__io__Error() {}

type _pkg_Option___Option___std__io__Error struct {
    _p0 _pkg_Option___std__io__Error
    _tag uint8
}

type _pkg_Option___std__io__PipePacket struct {
    _p0 _pkg_std__io__PipePacket
    _tag uint8
}

type _pkg_Option___std__fs__ModeFlags struct {
    _p0 _pkg_std__fs__ModeFlags
    _tag uint8
}

const (
    _pkg_std__utf8__REPLACEMENT rune = 65533
)

func main0() struct{} {
    var path_2 string = "goml-std-test.txt"
    var content string = "std-ok"
    var t27 _pkg_std__bytes__Bytes = std_bytes_Bytes_from_string(content)
    std_fs_write_bytes_structured(path_2, t27)
    var t1 _pkg_Result___string___std__fs__Error = std_fs_read_file_structured("goml-std-test.txt")
    var t2 string
    switch matched := t1.(type) {
    case _pkg_Result___string___std__fs__Error_Ok:
        t2 = matched._0
    case _pkg_Result___string___std__fs__Error_Err:
        var t24 _pkg_std__fs__Error = matched._0
        var t25 string = _goml_ToString_std_fs_Error_to_string(&t24)
        t2 = "err " + t25
    default:
        panic("non-exhaustive match")
    }
    var t21 string = _goml_ToString_string_to_string(t2)
    std_internal_host_println(t21)
    var t3 bool
    var path_1 string = "goml-std-test.txt"
    t3 = std_internal_host_file_exists(path_1)
    var t4 string = _goml_runtime_core_bool_to_string(t3)
    var t17 string = _goml_ToString_string_to_string(t4)
    std_internal_host_println(t17)
    var t5 _pkg_Result___Vec_of_string_end___std__fs__Error
    var path string = "."
    t5 = std_fs_read_dir_names_structured(path)
    var t6 string
    switch matched_1 := t5.(type) {
    case _pkg_Result___Vec_of_string_end___std__fs__Error_Ok:
        var t9 *_goml_vec_string = matched_1._0
        var t10 int = _goml_Vec_string_len(t9)
        var t11 bool = t10 > 0
        t6 = _goml_ToString_bool_to_string(t11)
    case _pkg_Result___Vec_of_string_end___std__fs__Error_Err:
        var t13 _pkg_std__fs__Error = matched_1._0
        var t14 string = _goml_ToString_std_fs_Error_to_string(&t13)
        t6 = "err " + t14
    default:
        panic("non-exhaustive match")
    }
    var t7 string = _goml_ToString_string_to_string(t6)
    std_internal_host_println(t7)
    return struct{}{}
}

func std_fs_read_file_structured(path string) _pkg_Result___string___std__fs__Error {
    var t0 _pkg_Result___std__bytes__Bytes___std__fs__Error = std_fs_read_bytes_structured(path)
    switch matched := t0.(type) {
    case _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok:
        var t1 _pkg_std__bytes__Bytes = matched._0
        var t2 _pkg_Result___string___std__utf8__Utf8Error
        var t10 *_goml_vec_uint8 = std_bytes_Bytes_to_vec(t1)
        t2 = std_utf8_decode(t10)
        var t3 closure_env_std_fs_read_file_structured_0 = closure_env_std_fs_read_file_structured_0{
            path: path,
        }
        var t4 func(_pkg_std__utf8__Utf8Error) _pkg_std__fs__Error = func(p0 _pkg_std__utf8__Utf8Error) _pkg_std__fs__Error {
            return closure_std_fs_read_file_structured_0_apply(t3, p0)
        }
        switch t2._tag {
        case 0:
            var t5 string = t2._p0
            return _pkg_Result___string___std__fs__Error_Ok{
                _0: t5,
            }
        case 1:
            var t7 _pkg_std__utf8__Utf8Error = t2._p1
            var t8 _pkg_std__fs__Error = t4(t7)
            return _pkg_Result___string___std__fs__Error_Err{
                _0: t8,
            }
        default:
            panic("non-exhaustive match")
        }
    case _pkg_Result___std__bytes__Bytes___std__fs__Error_Err:
        var t12 _pkg_std__fs__Error = matched._0
        return _pkg_Result___string___std__fs__Error_Err{
            _0: t12,
        }
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func std_fs_write_bytes_structured(path string, data _pkg_std__bytes__Bytes) _pkg_Result___unit___std__fs__Error {
    var t0 *_goml_vec_uint8 = data.values
    var t1 _goml_Tuple5_bool_int_bool_int_string = _goml_runtime_std_fs_write_bytes_v2(path, t0)
    var t2 bool = t1._0
    var t3 int = t1._1
    var t4 bool = t1._2
    var t5 int = t1._3
    var t6 string = t1._4
    if t2 {
        return _pkg_Result___unit___std__fs__Error_Ok{
            _0: struct{}{},
        }
    }
    var t8 _pkg_std__fs__Error
    var operation string = "write file"
    var t10 _pkg_std__io__ErrorKind = std_io_kind_from_code(t3)
    var t11 _goml_Option__string = _goml_Option__string{
        _p0: path,
        _tag: 1,
    }
    var t12 _goml_Option__isize
    if t4 {
        var t14 _goml_Option__isize = _goml_Option__isize{
            _p0: t5,
            _tag: 1,
        }
        t12 = t14
    } else {
        t12 = _goml_Option__isize{
            _tag: 0,
        }
    }
    t8 = std_fs_Error_new(t10, operation, t11, t12, t6)
    return _pkg_Result___unit___std__fs__Error_Err{
        _0: t8,
    }
}

func std_bytes_Bytes_from_string(value string) _pkg_std__bytes__Bytes {
    var t0 *_goml_vec_uint8 = _goml_runtime_core_string_to_bytes(value)
    return _pkg_std__bytes__Bytes{
        values: t0,
    }
}

func std_internal_host_println(value string) struct{} {
    _goml_runtime_std_io_println(value)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_std_fs_Error_to_string(self *_pkg_std__fs__Error) string {
    var t0 *_pkg_std__io__ErrorDetails = &(*self).details
    var t1 _goml_Option__string = (*t0).context_value
    switch t1._tag {
    case 0:
        var t2 string = (*t0).operation_value
        var t3 string = t2 + ": "
        var t4 string = (*t0).message_value
        return t3 + t4
    case 1:
        var t6 string = t1._p0
        var t7 string = (*t0).operation_value
        var t10 string = t7 + " " + t6 + ": "
        var t11 string = (*t0).message_value
        return t10 + t11
    default:
        panic("non-exhaustive match")
    }
}

func std_fs_read_bytes_structured(path string) _pkg_Result___std__bytes__Bytes___std__fs__Error {
    var t0 _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string = _goml_runtime_std_fs_read_bytes_v2(path)
    var t1 bool = t0._0
    var t2 *_goml_vec_uint8 = t0._1
    var t3 int = t0._2
    var t4 bool = t0._3
    var t5 int = t0._4
    var t6 string = t0._5
    if t1 {
        var t7 _pkg_std__bytes__Bytes
        var t9 _pkg_std__bytes__Bytes = _pkg_std__bytes__Bytes{
            values: t2,
        }
        t7 = t9
        return _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok{
            _0: t7,
        }
    }
    var t10 _pkg_std__fs__Error
    var operation string = "read file"
    var t12 _pkg_std__io__ErrorKind = std_io_kind_from_code(t3)
    var t13 _goml_Option__string = _goml_Option__string{
        _p0: path,
        _tag: 1,
    }
    var t14 _goml_Option__isize
    if t4 {
        var t16 _goml_Option__isize = _goml_Option__isize{
            _p0: t5,
            _tag: 1,
        }
        t14 = t16
    } else {
        t14 = _goml_Option__isize{
            _tag: 0,
        }
    }
    t10 = std_fs_Error_new(t12, operation, t13, t14, t6)
    return _pkg_Result___std__bytes__Bytes___std__fs__Error_Err{
        _0: t10,
    }
}

func std_fs_Error_new(kind _pkg_std__io__ErrorKind, operation string, path _goml_Option__string, raw_os_code _goml_Option__isize, message string) _pkg_std__fs__Error {
    var t0 _pkg_std__io__ErrorDetails
    var t2 _pkg_std__io__ErrorDetails = _pkg_std__io__ErrorDetails{
        kind_value: kind,
        operation_value: operation,
        context_value: path,
        raw_os_code_value: raw_os_code,
        message_value: message,
    }
    t0 = t2
    return _pkg_std__fs__Error{
        details: t0,
    }
}

func std_internal_host_file_exists(path string) bool {
    return _goml_runtime_std_fs_file_exists(path)
}

func _goml_Vec_string_len(self *_goml_vec_string) int {
    return vec_len__string(self)
}

func std_fs_read_dir_names_structured(path string) _pkg_Result___Vec_of_string_end___std__fs__Error {
    var t0 _goml_Tuple6_bool_10Vec_string_int_bool_int_string = _goml_runtime_std_fs_read_dir_v2(path)
    var t1 bool = t0._0
    var t2 *_goml_vec_string = t0._1
    var t3 int = t0._2
    var t4 bool = t0._3
    var t5 int = t0._4
    var t6 string = t0._5
    if !t1 {
        var t14 _pkg_std__fs__Error
        var operation string = "read directory"
        var t16 _pkg_std__io__ErrorKind = std_io_kind_from_code(t3)
        var t17 _goml_Option__string = _goml_Option__string{
            _p0: path,
            _tag: 1,
        }
        var t18 _goml_Option__isize
        if t4 {
            var t20 _goml_Option__isize = _goml_Option__isize{
                _p0: t5,
                _tag: 1,
            }
            t18 = t20
        } else {
            t18 = _goml_Option__isize{
                _tag: 0,
            }
        }
        t14 = std_fs_Error_new(t16, operation, t17, t18, t6)
        return _pkg_Result___Vec_of_string_end___std__fs__Error_Err{
            _0: t14,
        }
    }
    var for_limit int = vec_len__string(t2)
    var for_index int = 0
    for for_index < for_limit {
        var for_item string = vec_get__string(t2, for_index)
        for_index = for_index + 1
        var t11 _pkg_Result___unit___std__fs__Error = std_fs_validate_host_path(for_item, "read directory", path)
        switch matched := t11.(type) {
        case _pkg_Result___unit___std__fs__Error_Ok:
        case _pkg_Result___unit___std__fs__Error_Err:
            var t12 _pkg_std__fs__Error = matched._0
            return _pkg_Result___Vec_of_string_end___std__fs__Error_Err{
                _0: t12,
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return _pkg_Result___Vec_of_string_end___std__fs__Error_Ok{
        _0: t2,
    }
}

func std_bytes_Bytes_to_vec(self _pkg_std__bytes__Bytes) *_goml_vec_uint8 {
    return self.values
}

func std_utf8_decode(bytes *_goml_vec_uint8) _pkg_Result___string___std__utf8__Utf8Error {
    var t0 []uint8
    var t2 int = _goml_Vec_u8_len(bytes)
    t0 = func(p0 *_goml_vec_uint8, p1 int, p2 int) []uint8 {
        var view []uint8 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(bytes, 0, t2)
    return std_utf8_decode_slice(t0)
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func std_io_ErrorDetails_new(kind _pkg_std__io__ErrorKind, operation string, context _goml_Option__string, raw_os_code _goml_Option__isize, message string) _pkg_std__io__ErrorDetails {
    return _pkg_std__io__ErrorDetails{
        kind_value: kind,
        operation_value: operation,
        context_value: context,
        raw_os_code_value: raw_os_code,
        message_value: message,
    }
}

func std_fs_validate_host_path(value string, operation string, requested string) _pkg_Result___unit___std__fs__Error {
    var offset int = 0
    Loop_loop0:
    for {
        var t1 int = _goml_runtime_core_string_len(value)
        if offset < t1 {
            var t3 _goml_Tuple2_char_int
            var t12 _goml_Tuple3_bool_char_int = string_decode_utf8_at(value, offset)
            var t13 bool = t12._0
            var t14 rune = t12._1
            var t15 int = t12._2
            Shared_commute_arm0:
            for {
                if t13 {
                    var t16 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
                        _0: t14,
                        _1: t15,
                    }
                    t3 = t16
                    break Shared_commute_arm0
                }
                var t7 _goml_Option__string = _goml_Option__string{
                    _p0: requested,
                    _tag: 1,
                }
                var t8 _pkg_std__fs__Error
                var message string = "filesystem path is not valid UTF-8"
                var t10 _pkg_std__io__ErrorDetails = std_io_ErrorDetails_new(_goml_InvalidData, operation, t7, _goml_Option__isize{
                    _tag: 0,
                }, message)
                var t11 _pkg_std__fs__Error = _pkg_std__fs__Error{
                    details: t10,
                }
                t8 = t11
                return _pkg_Result___unit___std__fs__Error_Err{
                    _0: t8,
                }
            }
            var t4 int = t3._1
            offset = offset + t4
            continue
        } else {
            break Loop_loop0
        }
    }
    return _pkg_Result___unit___std__fs__Error_Ok{
        _0: struct{}{},
    }
}

func std_io_kind_from_code(code int) _pkg_std__io__ErrorKind {
    switch code {
    case 1:
        return _goml_NotFound
    case 2:
        return _goml_PermissionDenied
    case 3:
        return _goml_AlreadyExists
    case 4:
        return _goml_InvalidInput
    case 5:
        return _goml_InvalidData
    case 6:
        return _goml_TimedOut
    case 7:
        return _goml_Interrupted
    case 8:
        return _goml_UnexpectedEof
    case 9:
        return _goml_WriteZero
    case 10:
        return _goml_BrokenPipe
    case 11:
        return _goml_WouldBlock
    case 12:
        return _goml_Unsupported
    default:
        return _pkg_std__io__ErrorKind_Other
    }
}

func std_utf8_decode_slice(bytes []uint8) _pkg_Result___string___std__utf8__Utf8Error {
    var t0 _pkg_Result___unit___std__utf8__Utf8Error = std_utf8_validate(bytes)
    switch t0._tag {
    case 0:
    case 1:
        var t8 _pkg_std__utf8__Utf8Error = t0._p0
        return _pkg_Result___string___std__utf8__Utf8Error{
            _p1: t8,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
    var values *_goml_vec_uint8 = _goml_Slice_u8_to_vec(bytes)
    var t1 _goml_Tuple2_bool_string = string_from_utf8(values)
    var t2 bool = t1._0
    var t3 string = t1._1
    if t2 {
        return _pkg_Result___string___std__utf8__Utf8Error{
            _p0: t3,
            _tag: 0,
        }
    } else {
        var t5 _pkg_std__utf8__Utf8Error
        var valid_up_to int = 0
        var t7 _pkg_std__utf8__Utf8Error = _pkg_std__utf8__Utf8Error{
            valid_up_to_value: valid_up_to,
            error_length_value: _goml_Option__isize{
                _tag: 0,
            },
        }
        t5 = t7
        return _pkg_Result___string___std__utf8__Utf8Error{
            _p1: t5,
            _tag: 1,
        }
    }
}

func string_byte_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func std_utf8_validate(bytes []uint8) _pkg_Result___unit___std__utf8__Utf8Error {
    var index int = 0
    Loop_loop0:
    for {
        var t1 int = len(bytes)
        if index < t1 {
            var t3 int = len(bytes)
            var t4 []uint8 = func(p0 []uint8, p1 int, p2 int) []uint8 {
                var view []uint8 = p0[p1:p2]
                if p2 > len(p0) {
                    panic("slice bounds out of range")
                }
                return view
            }(bytes, index, t3)
            var t5 _pkg_std__utf8__Prefix = std_utf8_prefix(t4)
            switch t5._tag {
            case 0:
                var t6 int = t5._p1
                index = index + t6
                continue
            case 1:
                var t9 _goml_Option__isize = _goml_Option__isize{
                    _p0: 1,
                    _tag: 1,
                }
                var t10 _pkg_std__utf8__Utf8Error
                var t12 _pkg_std__utf8__Utf8Error = _pkg_std__utf8__Utf8Error{
                    valid_up_to_value: index,
                    error_length_value: t9,
                }
                t10 = t12
                return _pkg_Result___unit___std__utf8__Utf8Error{
                    _p0: t10,
                    _tag: 1,
                }
            case 2:
                var t13 _pkg_std__utf8__Utf8Error
                var t15 _pkg_std__utf8__Utf8Error = _pkg_std__utf8__Utf8Error{
                    valid_up_to_value: index,
                    error_length_value: _goml_Option__isize{
                        _tag: 0,
                    },
                }
                t13 = t15
                return _pkg_Result___unit___std__utf8__Utf8Error{
                    _p0: t13,
                    _tag: 1,
                }
            default:
                panic("non-exhaustive match")
            }
        } else {
            break Loop_loop0
        }
    }
    return _pkg_Result___unit___std__utf8__Utf8Error{
        _tag: 0,
    }
}

func _goml_Slice_u8_to_vec(self []uint8) *_goml_vec_uint8 {
    var t0 int = len(self)
    var result *_goml_vec_uint8 = vec_with_capacity__uint8(t0)
    var for_iter _goml_FnIterator__u8 = _goml_Slice_u8_iter(self)
    Loop_loop0:
    for {
        var for_next _goml_Option__u8
        var t3 func() _goml_Option__u8 = for_iter.next_fn
        for_next = t3()
        if for_next != _goml_Option__u8(0) {
            var t1 uint8 = uint8(uint16(for_next) - 1)
            vec_push__uint8(result, t1)
            continue
        } else {
            break Loop_loop0
        }
    }
    return result
}

func string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = _goml_runtime_core_string_len(t1)
        if index < t3 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                index = index + t7
                continue
            } else {
                return _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
            }
        } else {
            break Loop_loop0
        }
    }
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
}

func _goml_Vec_u8_len(self *_goml_vec_uint8) int {
    return vec_len__uint8(self)
}

func signed_decimal_string(value int64) string {
    if value < 0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        return "-" + t3
    } else {
        var t5 uint64 = uint64(int64(value))
        return decimal_string(t5)
    }
}

func string_decode_utf8_at(value string, index int) _goml_Tuple3_bool_char_int {
    var length int = string_byte_len(value)
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = index >= length
    }
    if t1 {
        return _goml_Tuple3_bool_char_int{
            _0: false,
            _1: 0,
            _2: 0,
        }
    }
    var t2 uint8 = string_byte_get(value, index)
    var first uint32 = uint32(uint8(t2))
    if first < 128 {
        var width int = 1
        var t4 _goml_Option__char = __goml_builtin_char_from_uint32(first)
        if t4 != _goml_Option__char(0) {
            var t6 rune = rune(uint64(t4) - 1)
            return _goml_Tuple3_bool_char_int{
                _0: true,
                _1: t6,
                _2: width,
            }
        } else {
            return utf8_invalid_decode()
        }
    } else {
        if first < 194 {
            return _goml_Tuple3_bool_char_int{
                _0: false,
                _1: 0,
                _2: 0,
            }
        }
        if first < 224 {
            var t11 int = length - index
            if t11 < 2 {
                return _goml_Tuple3_bool_char_int{
                    _0: false,
                    _1: 0,
                    _2: 0,
                }
            }
            var t13 int = index + 1
            var t14 uint8 = _goml_runtime_core_string_byte_get(value, t13)
            var second uint32 = uint32(uint8(t14))
            var t15 bool
            if second < 128 {
                t15 = true
            } else {
                t15 = second > 191
            }
            if t15 {
                return _goml_Tuple3_bool_char_int{
                    _0: false,
                    _1: 0,
                    _2: 0,
                }
            }
            var t17 uint32 = first & 31
            var t18 uint32 = t17 << 6
            var t19 uint32 = second & 63
            var t20 uint32 = t18 | t19
            var width_1 int = 2
            var t21 _goml_Option__char = __goml_builtin_char_from_uint32(t20)
            if t21 != _goml_Option__char(0) {
                var t23 rune = rune(uint64(t21) - 1)
                return _goml_Tuple3_bool_char_int{
                    _0: true,
                    _1: t23,
                    _2: width_1,
                }
            } else {
                return utf8_invalid_decode()
            }
        } else {
            if first < 240 {
                var t30 int = length - index
                if t30 < 3 {
                    return _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                }
                var t32 int = index + 1
                var t33 uint8 = string_byte_get(value, t32)
                var second_1 uint32 = uint32(uint8(t33))
                var t34 int = index + 2
                var t35 uint8 = string_byte_get(value, t34)
                var third uint32 = uint32(uint8(t35))
                var t36 bool = utf8_invalid_continuation(second_1)
                var t37 bool
                if t36 {
                    t37 = true
                } else {
                    if third < 128 {
                        t37 = true
                    } else {
                        t37 = third > 191
                    }
                }
                var t38 bool
                if t37 {
                    t38 = true
                } else {
                    if first == 224 {
                        t38 = second_1 < 160
                    } else {
                        t38 = false
                    }
                }
                var t39 bool
                if t38 {
                    t39 = true
                } else {
                    if first == 237 {
                        t39 = second_1 >= 160
                    } else {
                        t39 = false
                    }
                }
                if t39 {
                    return _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                }
                var t41 uint32 = first & 15
                var t42 uint32 = t41 << 12
                var t43 uint32 = second_1 & 63
                var t44 uint32 = t43 << 6
                var t45 uint32 = t42 | t44
                var t46 uint32 = third & 63
                var t47 uint32 = t45 | t46
                var width_2 int = 3
                var t48 _goml_Option__char = __goml_builtin_char_from_uint32(t47)
                if t48 != _goml_Option__char(0) {
                    var t50 rune = rune(uint64(t48) - 1)
                    return _goml_Tuple3_bool_char_int{
                        _0: true,
                        _1: t50,
                        _2: width_2,
                    }
                } else {
                    return utf8_invalid_decode()
                }
            } else {
                if first < 245 {
                    var t60 int = length - index
                    if t60 < 4 {
                        return utf8_invalid_decode()
                    }
                    var t62 int = index + 1
                    var t63 uint8 = string_byte_get(value, t62)
                    var second_2 uint32 = uint32(uint8(t63))
                    var t64 int = index + 2
                    var t65 uint8 = string_byte_get(value, t64)
                    var third_1 uint32 = uint32(uint8(t65))
                    var t66 int = index + 3
                    var t67 uint8 = string_byte_get(value, t66)
                    var fourth uint32 = uint32(uint8(t67))
                    var t68 bool = utf8_invalid_continuation(second_2)
                    var t69 bool
                    if t68 {
                        t69 = true
                    } else {
                        t69 = utf8_invalid_continuation(third_1)
                    }
                    var t70 bool
                    if t69 {
                        t70 = true
                    } else {
                        t70 = utf8_invalid_continuation(fourth)
                    }
                    var t71 bool
                    if t70 {
                        t71 = true
                    } else {
                        if first == 240 {
                            t71 = second_2 < 144
                        } else {
                            t71 = false
                        }
                    }
                    var t72 bool
                    if t71 {
                        t72 = true
                    } else {
                        if first == 244 {
                            t72 = second_2 > 143
                        } else {
                            t72 = false
                        }
                    }
                    if t72 {
                        return utf8_invalid_decode()
                    } else {
                        var t74 uint32 = first & 7
                        var t75 uint32 = t74 << 18
                        var t76 uint32 = second_2 & 63
                        var t77 uint32 = t76 << 12
                        var t78 uint32 = t75 | t77
                        var t79 uint32 = third_1 & 63
                        var t80 uint32 = t79 << 6
                        var t81 uint32 = t78 | t80
                        var t82 uint32 = fourth & 63
                        var t83 uint32 = t81 | t82
                        return utf8_valid_decode(t83, 4)
                    }
                } else {
                    return utf8_invalid_decode()
                }
            }
        }
    }
}

func std_utf8_prefix(input []uint8) _pkg_std__utf8__Prefix {
    var t0 int = len(input)
    if t0 == 0 {
        return _pkg_std__utf8__Prefix{
            _tag: 2,
        }
    }
    var first uint8 = input[0]
    if first < 128 {
        var t46 uint32 = uint32(uint8(first))
        var t47 _goml_Option__char = __goml_builtin_char_from_uint32(t46)
        var t48 rune
        if t47 != _goml_Option__char(0) {
            t48 = rune(uint64(t47) - 1)
        } else {
            t48 = _pkg_std__utf8__REPLACEMENT
        }
        return _pkg_std__utf8__Prefix{
            _p0: t48,
            _p1: 1,
            _tag: 0,
        }
    }
    var t3 bool = first >= 194
    var t4 bool
    if t3 {
        t4 = first <= 223
    } else {
        t4 = false
    }
    var t5 int
    if t4 {
        t5 = 2
    } else {
        var t39 bool = first >= 224
        var t40 bool
        if t39 {
            t40 = first <= 239
        } else {
            t40 = false
        }
        if t40 {
            t5 = 3
        } else {
            var t41 bool = first >= 240
            var t42 bool
            if t41 {
                t42 = first <= 244
            } else {
                t42 = false
            }
            if t42 {
                t5 = 4
            } else {
                return _pkg_std__utf8__Prefix{
                    _tag: 1,
                }
            }
        }
    }
    var t6 uint32 = uint32(uint8(first))
    var t7 uint32 = 127 >> t5
    var value uint32 = t6 & t7
    var for_index int = 1
    var t13 bool = first == 224
    var t14 bool = first == 244
    var t15 bool = first == 240
    var t16 bool = first == 237
    for for_index < t5 {
        var for_item int = for_index
        for_index = for_index + 1
        var t19 int = len(input)
        if for_item >= t19 {
            return _pkg_std__utf8__Prefix{
                _tag: 2,
            }
        }
        var next uint8 = input[for_item]
        var t21 bool
        if next >= 128 {
            t21 = next <= 191
        } else {
            t21 = false
        }
        if !t21 {
            return _pkg_std__utf8__Prefix{
                _tag: 1,
            }
        }
        var t23 bool = for_item == 1
        var t24 bool
        if t23 {
            var t29 bool
            if t13 {
                t29 = next < 160
            } else {
                t29 = false
            }
            var t30 bool
            if t29 {
                t30 = true
            } else {
                if t16 {
                    t30 = next > 159
                } else {
                    t30 = false
                }
            }
            var t31 bool
            if t30 {
                t31 = true
            } else {
                if t15 {
                    t31 = next < 144
                } else {
                    t31 = false
                }
            }
            if t31 {
                t24 = true
            } else {
                if t14 {
                    t24 = next > 143
                } else {
                    t24 = false
                }
            }
        } else {
            t24 = false
        }
        if t24 {
            return _pkg_std__utf8__Prefix{
                _tag: 1,
            }
        }
        var t25 uint32 = value << 6
        var t26 uint8 = next & 63
        var t27 uint32 = uint32(uint8(t26))
        value = t25 | t27
    }
    var t8 _goml_Option__char = __goml_builtin_char_from_uint32(value)
    var t9 rune
    if t8 != _goml_Option__char(0) {
        t9 = rune(uint64(t8) - 1)
    } else {
        t9 = _pkg_std__utf8__REPLACEMENT
    }
    return _pkg_std__utf8__Prefix{
        _p0: t9,
        _p1: t5,
        _tag: 0,
    }
}

func decimal_string(value uint64) string {
    if value == 0 {
        return "0"
    }
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    for remaining > 0 {
        var t17 uint64 = remaining % 10
        var t18 uint8 = uint8(uint64(t17))
        var t19 uint8 = t18 + 48
        vec_push__uint8(reversed, t19)
        var compound_old_1 uint64 = remaining
        var compound_value_1 uint64 = 10
        remaining = compound_old_1 / compound_value_1
    }
    var t1 int = vec_len__uint8(reversed)
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t2._1
}

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func string_byte_get(self string, index int) uint8 {
    return _goml_runtime_core_string_byte_get(self, index)
}

func utf8_valid_decode(value uint32, width int) _goml_Tuple3_bool_char_int {
    var t1 rune
    var t3 bool = utf8_valid_scalar(value)
    Shared_commute_arm0:
    for {
        if t3 {
            var t4 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
            t1 = t4._1
        } else {
            break Shared_commute_arm0
        }
        return _goml_Tuple3_bool_char_int{
            _0: true,
            _1: t1,
            _2: width,
        }
    }
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func utf8_invalid_continuation(value uint32) bool {
    if value < 128 {
        return true
    } else {
        return value > 191
    }
}

func _goml_Slice_u8_iter(self []uint8) _goml_FnIterator__u8 {
    var index *_goml_ref_int = ref__int(0)
    var len_ int = len(self)
    var t0 closure_env_Slice_u8_iter_0 = closure_env_Slice_u8_iter_0{
        index: index,
        len: len_,
        self: self,
    }
    var t1 func() _goml_Option__u8 = func() _goml_Option__u8 {
        return closure_Slice_u8_iter_0_apply(t0)
    }
    return _goml_FnIterator__u8{
        next_fn: t1,
    }
}

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    if value <= 1114111 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            t6 = value <= 57343
        } else {
            t6 = false
        }
        t0 = !t6
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        return _goml_Option__char(uint64(uint32(t2)) + 1)
    } else {
        return _goml_Option__char(0)
    }
}

func utf8_valid_scalar(value uint32) bool {
    if value <= 1114111 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            t2 = value <= 57343
        } else {
            t2 = false
        }
        return !t2
    } else {
        return false
    }
}

func closure_std_fs_read_file_structured_0_apply(env closure_env_std_fs_read_file_structured_0, error_ _pkg_std__utf8__Utf8Error) _pkg_std__fs__Error {
    var path string = env.path
    var t0 _goml_Option__string = _goml_Option__string{
        _p0: path,
        _tag: 1,
    }
    var t1 string
    var t4 string = "invalid UTF-8 at byte "
    var t5 int = error_.valid_up_to_value
    var t6 string = _goml_ToString_isize_to_string(t5)
    t1 = t4 + t6
    var operation string = "read file"
    var t2 _pkg_std__io__ErrorDetails = std_io_ErrorDetails_new(_goml_InvalidData, operation, t0, _goml_Option__isize{
        _tag: 0,
    }, t1)
    return _pkg_std__fs__Error{
        details: t2,
    }
}

func closure_Slice_u8_iter_0_apply(env closure_env_Slice_u8_iter_0) _goml_Option__u8 {
    var index *_goml_ref_int = env.index
    var len_ int = env.len
    var self []uint8 = env.self
    var current int = ref_get__int(index)
    if current < len_ {
        var value uint8 = self[current]
        var t1 int = current + 1
        ref_set__int(index, t1)
        return _goml_Option__u8(uint16(uint8(value)) + 1)
    } else {
        return _goml_Option__u8(0)
    }
}

func main() {
    main0()
}
