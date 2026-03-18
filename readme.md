## 대소문자 바꿔서 출력하기 20260318

### 문제 설명

> 영어 알파벳으로 이루어진 문자열 str이 주어집니다. 각 알파벳을 대문자는 소문자로 소문자는 대문자로 변환해서 출력하는 코드를 작성해 보세요.

### 제한사항

- 1 ≤ str의 길이 ≤ 20
- str은 알파벳으로 이루어진 문자열입니다.

### 입출력 예

> 입력 #1

`aBcDeFg`

출력 #1

`AbCdEfG`

### 첫번째 풀이

```go
package main

import "fmt"
import "strings"

func main() {
    var s1 string
    fmt.Scan(&s1)

    for _, s := range s1 {
        switch {
            case s >= "A" && s <= "Z":
            fmt.Printf("%s", strings.ToLower(s))
            default:
            fmt.Printf("%s", strings.ToUpper(s))
        }
    }

}
```

**결과**

```go
# command-line-arguments
../src/main.go:14:20: cannot use "A" (type untyped string) as type rune
../src/main.go:14:32: cannot use "Z" (type untyped string) as type rune
../src/main.go:15:45: cannot use s (type rune) as type string in argument to strings.ToLower
../src/main.go:17:45: cannot use s (type rune) as type string in argument to strings.ToUpper
테스트 결과 (~˘▾˘)~
1개 중 0개 성공
```

```go
for _, s := range s1
```

여기서 `s`의 타입은 `rune (int32)` 임

```go
s >= "A"   // ❌ string
strings.ToLower(s) // ❌ string 함수
```

`string`이랑 `rune`을 섞어서 사용함 → 에러

### 해결방법 1

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	var s1 string
	fmt.Scan(&s1)

	var result string

	for _, s := range s1 {
		if s >= 'A' && s <= 'Z' {
			result += strings.ToLower(string(s))
		} else {
			result += strings.ToUpper(string(s))
		}
	}

	fmt.Println(result)
}
```

1️⃣ `'A'` vs `"A"`

```go

'A'  // rune (문자 1개)
"A"  // string (문자열)
```

👉 비교할 땐 `'A'` 써야 함

2️⃣ `rune` → `string` 변환

```go
string(s)
```

👉 `strings.ToLower`는 `string`만 받음

### 해결방법2 (간단한 방식)

```go
for _, s := range s1 {
    switch {
        case 'a' <= s && s <= 'z':
        fmt.Printf("%c", s - 'a' + 'A')
        default:
        fmt.Printf("%c", s - 'A' + 'a')
    }
}
```

`%c`

```go
fmt.Printf("%c", 값)
```

> 👉 숫자를 문자로 출력
