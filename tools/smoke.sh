#!/usr/bin/env bash
set -euo pipefail

repository_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repository_root"
binary="$repository_root/_artifact/gomlgo-build/bin/cmd/gomlgo/gomlgo"
output="$repository_root/_artifact/smoke"
mkdir -p "$output"

"$binary" scan testdata/execute/pure/basic_values/main.go > "$output/scan.json"
"$binary" parse testdata/execute/pure/basic_values/main.go > "$output/parse.json"
"$binary" check testdata/execute/pure/basic_values/main.go > "$output/check.json"

for fixture in pure/basic_values pure/float_conversion pure/integer_float_conversion pure/native_calls pure/native_bytes pure/native_generics pure/native_slice_views pure/native_globals pure/native_global_reads pure/native_global_streams pure/native_output_order pure/native_global_image pure/native_zero_types pure/native_collect pure/native_send_select native_callback; do
    source_file="testdata/execute/$fixture/main.go"
    label="${fixture//\//-}"
    bash toolchain/go.sh run "$source_file" > "$output/$label.expected" 2> "$output/$label.expected.stderr"
    "$binary" run "$source_file" > "$output/$label.actual" 2> "$output/$label.actual.stderr"
    diff -u "$output/$label.expected" "$output/$label.actual"
    diff -u "$output/$label.expected.stderr" "$output/$label.actual.stderr"
done

printf 'input\0test\n中文\n' > "$output/native-copy.input"
"$binary" run testdata/execute/pure/native_global_streams/main.go -- copy < "$output/native-copy.input" > "$output/native-copy.output" 2> "$output/native-copy.stderr"
cmp "$output/native-copy.input" "$output/native-copy.output"
test ! -s "$output/native-copy.stderr"

for mode in exit panic; do
    code=0
    "$binary" run testdata/execute/pure/native_output_order/main.go -- "$mode" > "$output/native-$mode.stdout" 2> "$output/native-$mode.stderr" || code=$?
    test ! -s "$output/native-$mode.stdout"
    if [[ "$mode" == exit ]]; then
        test "$code" -eq 7
        diff -u "$output/pure-native_output_order.expected.stderr" "$output/native-$mode.stderr"
    else
        test "$code" -eq 1
        { cat "$output/pure-native_output_order.expected.stderr"; printf 'cleanup\npanic: output check'; } > "$output/native-panic.expected"
        diff -u "$output/native-panic.expected" "$output/native-$mode.stderr"
    fi
done

"$binary" run testdata/execute/pure/generated_task_scope/main.goml.go > "$output/generated-task-scope.actual"
diff -u testdata/execute/pure/generated_task_scope/main.goml.out "$output/generated-task-scope.actual"

for order in forward reverse; do
    sources=(testdata/execute/multifile/main.go testdata/execute/multifile/helpers.go)
    if [[ "$order" == reverse ]]; then
        sources=("${sources[1]}" "${sources[0]}")
    fi
    bash toolchain/go.sh run "${sources[@]}" hello --seed helper.go > "$output/multifile-$order.expected" 2> "$output/multifile-$order.expected.stderr"
    "$binary" run "${sources[@]}" -- hello --seed helper.go > "$output/multifile-$order.actual" 2> "$output/multifile-$order.actual.stderr"
    diff -u "$output/multifile-$order.expected" "$output/multifile-$order.actual"
    diff -u "$output/multifile-$order.expected.stderr" "$output/multifile-$order.actual.stderr"
done

if "$binary" run testdata/execute/multifile/main.go testdata/execute/multifile/./main.go > "$output/multifile-duplicate.stdout" 2> "$output/multifile-duplicate.stderr"; then
    exit 1
fi
grep -Fq 'duplicate Go source file' "$output/multifile-duplicate.stdout"

for tags in '' gomlgo_directory_feature; do
    label="directory-${tags:-default}"
    (cd testdata/execute/directory && bash "$repository_root/toolchain/go.sh" run -tags "$tags" . hello --seed helper.go) > "$output/$label.expected" 2> "$output/$label.expected.stderr"
    "$binary" run --tags "$tags" ./testdata/execute/directory -- hello --seed helper.go > "$output/$label.actual" 2> "$output/$label.actual.stderr"
    diff -u "$output/$label.expected" "$output/$label.actual"
    diff -u "$output/$label.expected.stderr" "$output/$label.actual.stderr"
    (cd testdata/execute/directory && "$binary" run --tags "$tags" . -- hello --seed helper.go) > "$output/$label-dot.actual" 2> "$output/$label-dot.actual.stderr"
    diff -u "$output/$label.expected" "$output/$label-dot.actual"
    diff -u "$output/$label.expected.stderr" "$output/$label-dot.actual.stderr"
done

if "$binary" run testdata/execute/directory testdata/execute/directory/main.go > "$output/directory-mixed.stdout" 2> "$output/directory-mixed.stderr"; then
    exit 1
fi
grep -Fq 'one directory or explicit Go files' "$output/directory-mixed.stdout"

"$binary" run ./testdata/execute/pure/native_calls > "$output/directory-native.actual" 2> "$output/directory-native.actual.stderr"
diff -u "$output/pure-native_calls.expected" "$output/directory-native.actual"
diff -u "$output/pure-native_calls.expected.stderr" "$output/directory-native.actual.stderr"

(cd testdata/execute/localimports && bash "$repository_root/toolchain/go.sh" run .) > "$output/localimports.expected" 2> "$output/localimports.expected.stderr"
"$binary" run ./testdata/execute/localimports > "$output/localimports.actual" 2> "$output/localimports.actual.stderr"
diff -u "$output/localimports.expected" "$output/localimports.actual"
diff -u "$output/localimports.expected.stderr" "$output/localimports.actual.stderr"

modules="$repository_root/testdata/execute/moduledeps"
for work in off "$modules/go.work"; do
    label="modules-${work##*/}"
    if GOWORK="$work" "$binary" run "$modules/app" > "$output/$label.denied" 2>&1; then
        exit 1
    fi
    grep -Fq 'only supports imports from the entry module' "$output/$label.denied"
    (cd "$modules/app" && GOWORK="$work" GOPROXY=off GONOPROXY=none bash "$repository_root/toolchain/go.sh" run -mod=readonly .) > "$output/$label.expected" 2> "$output/$label.expected.stderr"
    GOWORK="$work" "$binary" run --allow-deps "$modules/app" > "$output/$label.actual" 2> "$output/$label.actual.stderr"
    diff -u "$output/$label.expected" "$output/$label.actual"
    diff -u "$output/$label.expected.stderr" "$output/$label.actual.stderr"
done

if "$binary" run --allow-deps "$modules/app/main.go" > "$output/modules-files.stdout" 2>&1; then
    exit 1
fi
grep -Fq -- '--allow-deps requires a package directory' "$output/modules-files.stdout"

GOWORK=off GOMLGO_TEST_CLI="$binary" bash toolchain/go.sh test -count=1 ./testdata/execute/moduledeps
