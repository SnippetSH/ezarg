# ezarg

[English](README.md) | 한국어

Go용 가벼운 커맨드라인 인자 파서입니다. 옵션을 선언하고, 파싱하고, 타입별 getter로 값을 꺼내 씁니다.

## 설치

```sh
go get github.com/SnippetSH/ezarg
```

## 빠른 시작

```go
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/SnippetSH/ezarg"
)

func main() {
	p := ezarg.New(ezarg.NewHelpArg())

	p.Add("--dir", ezarg.Short("-d"), ezarg.Arg("<path>"), ezarg.Default("./"), ezarg.Help("working directory"))
	p.Add("--count", ezarg.Short("-n"), ezarg.Arg("<n>"), ezarg.Required(), ezarg.Help("repeat count"))
	p.Add("--tags", ezarg.Short("-t"), ezarg.Arg("<a,b,...>"), ezarg.List(), ezarg.Help("tag list"))
	p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag(), ezarg.Help("verbose output"))

	args, err := p.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		p.Helper.PrintArgs()
		os.Exit(2)
	}

	dir, _ := args.String("dir")
	count, err := args.Int("count")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	verbose, _ := args.Bool("verbose")

	tags, err := args.Strings("tags")
	if errors.Is(err, ezarg.ErrNotSet) {
		tags = nil // --tags 를 주지 않음
	}

	fmt.Printf("dir=%s count=%d verbose=%v tags=%q\n", dir, count, verbose, tags)
}
```

```console
$ app -n 3 --tags a, b, c -v
dir=./ count=3 verbose=true tags=["a" "b" "c"]

$ app --dir x
error: missing required option: --count
  -d,  --dir <path>      working directory
  -n,  --count <n>       repeat count
  -t,  --tags <a,b,...>  tag list
  -v,  --verbose         verbose output
```

## 옵션 선언

`p.Add(name, opts...)`로 옵션을 등록합니다. `name`은 `-`로 시작해야 하고(예: `--dir`), 같은 이름을 두 번 등록하면 panic이 납니다.

| Option | 설명 |
| --- | --- |
| `Short("-d")` | 짧은 이름. `-`까지 포함해서 적습니다. |
| `Help("...")` | 도움말에 표시할 설명 |
| `Arg("<path>")` | 도움말에서 옵션 이름 뒤에 붙는 값 표기 |
| `Default(v)` | 기본값. 어떤 타입이든 `fmt.Sprint`로 문자열로 저장됩니다. |
| `Required()` | 필수 옵션. 빠지면 `Parse`가 에러를 반환합니다. |
| `Flag()` | 값을 받지 않는 bool 스위치. 주면 `true`, 기본값은 `false`입니다. |
| `List()` | 쉼표로 구분된 여러 값을 받습니다. 아래 참고. |

### 리스트 옵션

`List()`로 선언한 옵션은 다음 옵션이 나오기 전까지의 토큰을 모두 모아 쉼표로 나눕니다. 공백과 빈 항목은 제거됩니다. (`AllowPositional()`을 켜면 규칙이 달라집니다. [위치 인자](#위치-인자) 참고.)

```sh
app --tags a, b, c        # ["a" "b" "c"]
app --tags "a, b,c"       # ["a" "b" "c"]
app -t a --tags b,c       # ["a" "b" "c"]  (반복하면 이어 붙음)
```

기본값을 줄 때는 슬라이스가 아니라 쉼표로 이은 문자열을 넘기세요. `Default([]string{"a","b"})`는 `"[a b]"`로 저장됩니다.

```go
p.Add("--tags", ezarg.List(), ezarg.Default("a,b"))
```

## 위치 인자

기본적으로 옵션이 아닌 토큰은 `unexpected argument` 에러입니다. 하위 명령(`app model opus`)처럼 위치 인자가 필요하면 파싱 전에 `AllowPositional()`을 호출하세요. 옵션이 아닌 토큰은 순서대로 모여 `args.Positional()`로 꺼낼 수 있습니다.

```go
p := ezarg.New()
p.AllowPositional()
p.Add("--verbose", ezarg.Short("-v"), ezarg.Flag())
p.Add("--ext", ezarg.Short("-e"), ezarg.List())

args, err := p.Parse(os.Args[1:])
// ...
cmd := args.Positional() // []string, 없으면 길이 0
```

```sh
app model opus -v        # positional=["model" "opus"]  verbose=true (옵션은 어디에 와도 됨)
app -e go version        # ext=["go"]  positional=["version"]
app -e a, b, c x         # ext=["a" "b" "c"]  positional=["x"]
app -v -- -x y           # verbose=true  positional=["-x" "y"]
```

켜면 달라지는 점:

- **리스트 옵션:** 첫 토큰은 항상 받고, 그 토큰이 쉼표로 끝날 때만 다음 토큰을 이어서 받습니다. 그래서 `-e go version`의 `version`은 리스트에 들어가지 않습니다. 공백만으로 나눈 `--tags a b c`는 `tags=["a"]`, `positional=["b" "c"]`가 되니 `a,b,c`나 `a, b, c`로 쓰세요.
- **`--`:** 그 뒤의 토큰은 `-`로 시작해도 전부 위치 인자로 취급합니다. 끄면 `--`는 `unknown option` 에러입니다.
- **오타:** 잘못 입력한 단어도 에러 없이 위치 인자로 들어갑니다. 위치 인자를 받지 않는 경우라면 `len(args.Positional()) > 0`을 직접 확인하세요.

## 값 넘기는 방법

값은 다음 토큰으로 넘기거나(`--dir x`), `=`로 붙여서 넘길 수 있습니다(`--dir=x`). 짧은 이름도 같습니다(`-d=x`).

```sh
app --dir=./out -n=3
app --tags=a,b,c          # ["a" "b" "c"]
app --tags=a --tags b     # ["a" "b"]  (리스트는 섞어서 반복해도 이어 붙음)
app --dir=                # 에러: 값이 비어 있음
app --verbose=true        # 에러: Flag()는 값을 받지 않음
```

`=`는 첫 번째 것만 기준으로 나누므로 `--opt=a=b`의 값은 `a=b`입니다.

### `-`로 시작하는 값

일반 옵션(Flag, List가 아닌 옵션)은 다음 토큰이 **등록된 옵션이 아니면** `-`로 시작해도 값으로 받습니다. 그래서 음수나 `-`(stdin 관례) 같은 값을 그대로 넘길 수 있습니다.

```sh
app -n -1                 # count=-1
app --dir -               # dir="-"
app --dir -v              # -v가 등록된 옵션이면 에러: option --dir needs a value
app --dir=-v              # 이렇게 쓰면 등록된 옵션 이름이라도 값으로 받음
```

리스트 옵션은 `-`로 시작하는 토큰을 만나면 거기서 멈춥니다. `-`로 시작하는 항목이 필요하면 `--tags=-a,-b`처럼 `=`를 쓰세요.

## 파싱

- `p.Parse(argv []string) (*ezarg.Args, error)`: 보통 `os.Args[1:]`을 넘깁니다.
- `p.MustParse() *ezarg.Args`: `os.Args`를 파싱하고, 에러가 나면 메시지를 stderr에 출력한 뒤 종료 코드 2로 끝냅니다.

`Parse`가 에러를 반환하는 경우는 다음과 같습니다.

- 등록하지 않은 옵션: `unknown option: --foo`
- 옵션이 아닌 인자: `unexpected argument: foo` (`AllowPositional()`을 켜지 않았을 때)
- 값이 필요한 옵션에 값이 없음: `option --dir needs a value ...` (`--dir=`처럼 빈 값도 포함)
- `Flag()` 옵션에 `=`로 값을 줌: `option --verbose does not take a value`
- 필수 옵션이 빠짐: `missing required option: --count`

## 값 읽기

getter에는 앞의 `-`를 뺀 긴 이름을 넘깁니다(`"dir"`, `"tags"`).

| 메서드 | 반환 타입 |
| --- | --- |
| `String(name)` | `string` |
| `Int(name)` | `int` |
| `Bool(name)` | `bool` |
| `Strings(name)` | `[]string` (`List()` 옵션용) |
| `Ints(name)` | `[]int` (`List()` 옵션용) |

- 값도 기본값도 없는 옵션은 `ezarg.ErrNotSet`을 감싼 에러를 반환합니다. `errors.Is(err, ezarg.ErrNotSet)`로 확인하세요.
- 등록하지 않은 이름을 넘기면 `undefined option` 에러를 반환합니다.
- 타입 변환에 실패하면 `--count: expected int, got "abc"`처럼 옵션 이름이 포함된 에러를 반환합니다.

## 도움말

`New`에 `NewHelpArg()`를 넘기면 등록한 옵션 목록이 쌓이고, `p.Helper.PrintArgs()`로 stdout에 출력할 수 있습니다. `-h`/`--help`를 자동으로 처리하지는 않으니 필요하면 `Flag()`로 직접 등록하세요.

```go
p.Add("--help", ezarg.Short("-h"), ezarg.Flag(), ezarg.Help("show help"))
// ...
if h, _ := args.Bool("help"); h {
	p.Helper.PrintArgs()
	os.Exit(0)
}
```

`New()`를 인자 없이 호출해도 되지만, 이때 `p.Helper`는 `nil`이고 `PrintArgs()`는 아무것도 출력하지 않습니다.

## 제약 사항

- 위치 인자는 기본적으로 받지 않습니다. `AllowPositional()`로 켤 수 있습니다.
- 등록된 옵션 이름과 같은 값(예: `--dir -v`)은 옵션으로 해석됩니다. `--dir=-v`로 쓰세요.
- 리스트 옵션은 공백으로 이어지는 `-`로 시작하는 항목을 받지 않습니다. `--tags=-a,-b`로 쓰세요.
- 짧은 옵션 묶음(`-abc`)이나 붙여 쓰기(`-n3`)는 지원하지 않습니다.
- 리스트 항목 안에 쉼표를 넣을 수 없습니다.

## License

[LICENSE](LICENSE)를 참고하세요.
