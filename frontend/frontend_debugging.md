브라우저에서 화면이 멈추는 버그를 어떻게 추적하고 고치나요?

---

# 버그 수정 순서

```mermaid
flowchart LR
    A[① 재현] --> B[② 원인 확정] --> C[③ 최소 수정] --> D[④ 검증] --> E[⑤ 커밋]
```

- 추측으로 고치지 않고 **증거로 원인을 확정한 뒤** 고침
- 백엔드에서 스택 트레이스와 요청 로그를 보고 고치는 것과 같은 흐름

# 예시: 목록 화면이 하얗게 멈춤

## ① 재현: Console 탭

- 개발자 도구(F12) → **Console** 탭에서 빨간 오류를 확인

```
Failed to load resource: the server responded with a status of 401 (UNAUTHORIZED)
Uncaught TypeError: Cannot read properties of null (reading 'split')
    at ProductItem (ProductItem.tsx:17)
```

- 오류가 여러 개 섞여 있으면 **화면을 멈춘 `Uncaught` 오류**를 골라냄
- 401처럼 원래부터 나던 요청 오류는 이번 증상과 관계없을 수 있음
- `null` 에서 `split` 을 꺼내려 했다 → 17번째 줄의 값이 `null` 이었다는 뜻

> ### **Uncaught TypeError**
> - 실행 중 잘못된 종류의 값을 다루다 난 오류를 아무도 잡지(catch) 않은 것
> - React에서는 렌더링 중 이 오류가 나면 화면 전체가 사라짐
> - Python의 `AttributeError: 'NoneType' object has no attribute 'split'` 과 같음

## ② 원인 확정: Network 탭

- **Network** 탭에서 목록 API 요청(상태 200)을 고르고 **Preview** 에서 응답을 확인
- 문제 행의 `dueDate` 가 `null` 인 것을 찾음

> 응답이 정말 비어 있었다면 그릴 행이 0개라서 `split` 도 실행되지 않음. 오류가 났다는 것은 **행이 있었다는 증거**

## ③ 최소 수정

```diff
- const date = item.dueDate.split(' ')[0];
+ const date = typeof item.dueDate === 'string' ? item.dueDate.split(' ')[0] : '-';
```

- **문제 경우(null)만 막고, 정상 경우의 동작은 그대로** 둠
- `const date = item.dueDate;` 처럼 `split` 을 지우면 멈추지는 않지만 시간까지 보이는 **회귀(regression)**가 생김
- 빈 값은 프로젝트의 관례(`'-'`)를 따름

## ④ 검증

- 화면: 날짜가 있는 행과 없는 행이 각각 제대로 보이는지
- 타입 검사: `npx tsc --noEmit -p .`
- 린트: 고친 파일에 ESLint 경고가 없는지
- 같은 패턴(`.split` 등)을 쓰는 다른 곳이 있는지 검색

## ⑤ 커밋

- 고친 줄만 커밋에 들어갔는지 `git diff` 로 확인 (저장 시 자동 포맷이 다른 줄을 바꾸기 쉬움)

# 왜 타입 검사가 이 버그를 못 잡았나

- 모델의 타입이 `dueDate: any` 였음 → 타입 검사가 꺼진 상태
- 이 상태에서 "tsc 오류 0건"은 **아무것도 검사하지 않았다는 뜻**
- 타입을 `string | null` 처럼 사실대로 바꾸면 tsc가 같은 실수를 미리 알려 줌

> 주의 사항
> - 타입을 고치면 그 값을 쓰는 다른 화면까지 수정이 번질 수 있음
> - 버그 수정(화면 멈춤 해결)과 타입 정리(리팩터링)는 **별도 작업**으로 나누는 것이 좋음
> - 버그 수정은 최소 범위로, 리팩터링은 담당자와 상의한 뒤 따로 진행
