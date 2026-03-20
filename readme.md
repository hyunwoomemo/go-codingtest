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

## 문자열 겹쳐쓰기

### 문제 설명

> 문자열 my_string, overwrite_string과 정수 s가 주어집니다.
> 문자열 my_string의 인덱스 s부터 overwrite_string의 길이만큼을 문자열 overwrite_string으로 바꾼 문자열을 return 하는 solution 함수를 작성해 주세요.

### 제한사항

- my_string와 overwrite_string은 숫자와 알파벳으로 이루어져 있습니다.
- 1 ≤ overwrite_string의 길이 ≤ my_string의 길이 ≤ 1,000
- 0 ≤ s ≤ my_string의 길이 - overwrite_string의 길이

### 나의 풀이

```go
func solution(my_string string, overwrite_string string, s int) string {

    res := my_string
    for i:=0;i<len(overwrite_string);i++ {
        res[i + s] = overwrite_string[i]
    }

    return res

}
```

에러 발생

go에서 `문자열은 수정 불가능(immutable)`

```go
res[i + s] = overwrite_string[i] // 에러 !!
```

### 해결 방법 1 (정석: 슬라이스 변환)

```go
func solution(my_string string, overwrite_string string, s int) string {
	res := []rune(my_string) // 문자열 → rune 슬라이스

	for i := 0; i < len(overwrite_string); i++ {
		res[i+s] = rune(overwrite_string[i])
	}

	return string(res)
}
```

🔥 핵심 포인트

1️⃣ string → []rune 변환

```go

[]rune(my_string)
```

👉 수정 가능한 배열로 바뀜

2️⃣ 다시 string으로

```go
string(res)
```

### 🚀 더 깔끔한 방법 (추천)

```go
func solution(my_string string, overwrite_string string, s int) string {
	return my_string[:s] + overwrite_string + my_string[s+len(overwrite_string):]
}
```

🔥 이게 좋은 이유

- 문자열 수정 안 함
- 슬라이싱으로 처리
- 코드 짧고 버그 없음

**기본 형태**

```go
str[a:b]
```

> a 이상 ~ b 미만

---

## Binary Search

```go
package main

import "fmt"

func main() {
	index := BinarySearch([]int{1, 3, 5, 7, 9}, 3)

	fmt.Println(index)
}

func BinarySearch(arr []int, target int) int {
	left, right := 0, len(arr)-1

	for left <= right {

		mid := left + (right-left)/2

		if arr[mid] == target {
			return mid
		}

		if arr[mid] < target {
			left = mid + 1
		}

		if arr[mid] > target {
			right = mid - 1
		}

	}

	return -1
}
```

### 핵심 포인트

```go
mid := left + (right-left)/2
```

## Recursive Binary Search

```go
package main

import "fmt"

func main() {
	arr := []int{1, 3, 4, 6, 9}
	index := BinarySearchRecursive(arr, 9, 0, 4)
	fmt.Println(index)
}

func BinarySearchRecursive(arr []int, target int, left int, right int) int {

	if left > right {
		return -1
	}

	mid := left + (right-left)/2

	if arr[mid] == target {
		return mid
	} else if arr[mid] > target {
		return BinarySearchRecursive(arr, target, left, mid-1)
	} else {
		return BinarySearchRecursive(arr, target, mid+1, right)
	}
}

```

## Find Insert Position - Lower Bound

```go
func FindInsertPosition(arr []int, target int) int {
	left, right := 0, len(arr)

	for left < right {
		mid := left + (right-left)/2

		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}

```

### Lower Bound

Lower bound는 정렬된 배열에서 target보다 크거나 같은 값이 처음 나오는 위치(index)를 찾는 패턴

- 만약 target이 배열에 있으면 → target의 첫 위치
- 없으면 → target이 들어가야 하는 위치

| 구분        | 의미                           | 조건                                  |
| ----------- | ------------------------------ | ------------------------------------- |
| Lower Bound | target보다 크거나 같은 첫 위치 | `arr[mid] >= target` → right = mid    |
| Upper Bound | target보다 큰 첫 위치          | `arr[mid] <= target` → left = mid + 1 |

### Upper Bound

```go
func UpperBound(arr []int, target int) int {
	left, right := 0, len(arr) // right = len(arr) 주의
	for left < right {
		mid := left + (right-left)/2
		if arr[mid] <= target {  // <= 인게 LowerBound와 다른 점
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}
```
