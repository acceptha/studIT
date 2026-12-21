TypeScript 타입은 런타임에도 남아 있나요? any · 유니언 · 타입 좁히기에 대해 설명해주세요.

---

# TypeScript 타입

- JavaScript에 타입 표기를 더한 언어
- 타입은 **컴파일할 때만 검사하고, JS로 바뀌면서 지워짐** (type erasure)
- 즉, 실행 중(런타임)에는 타입 정보가 남지 않음

| | TypeScript | Python |
|---|---|---|
| 비슷한 것 | **mypy 타입 힌트** | `def f(x: str) -> int` |
| 다른 것 | Pydantic처럼 실행 중에 값을 검사하지 않음 | Pydantic은 런타임에 검증 |

- 서버가 타입과 다른 값(예: `null`)을 보내도 TS는 막지 못함
- 그래서 **타입은 실제로 들어오는 값과 같게** 적어야 의미가 있음

## 구조적 타이핑

- 타입 이름이 아니라 **모양(가진 속성)**이 같으면 같은 타입으로 봄
- Python의 덕 타이핑을 정적으로 검사하는 것과 비슷함

# 개발 서버가 코드를 검사하는 3단계

```mermaid
flowchart LR
    A[TS 코드] --> B[① 타입 검사<br/>TS 검사기]
    A --> C[② JS 변환<br/>Babel]
    C --> D[③ 브라우저 실행<br/>JS 엔진]
```

| 단계 | 하는 일 | 실패하면 |
|---|---|---|
| ① 타입 검사 | 타입이 맞는지 확인 | 오류 오버레이 표시 (설정에 따라 실행은 계속될 수 있음) |
| ② JS 변환 | 타입을 지우고 JS로 바꿈 | 문법 오류면 빌드가 멈춤 |
| ③ 실행 | 브라우저가 JS를 실행 | `TypeError` 등으로 **화면이 하얗게 멈춤** |

- 타입 검사만 따로 돌리는 명령: `npx tsc --noEmit -p .`
  - `--noEmit`: tsc가 JS 파일을 만들지 않고 검사만 함 (mypy 실행과 같음)
  - `-p .`: 현재 폴더의 `tsconfig.json` 설정을 사용 (`mypy.ini` 와 같은 역할)

# interface와 type

```ts
interface Product {
  id: number;
  name: string;
}

type SortOrder = 'ASC' | 'DESC';
```

- `interface`: **객체 모양** 전용
- `type`: 유니언, 리터럴 등 **어떤 타입에든** 이름을 붙임
- interface 자체를 유니언으로 만들 수는 없지만, 속성 하나의 타입을 유니언으로 쓰는 것은 가능

# 리터럴 타입과 넓혀짐 (widening)

```ts
const a = 'DESC';            // 타입: 'DESC'
let b = 'DESC';              // 타입: string
const c = { k: 'DESC' };     // 타입: { k: string }
const d = { k: 'DESC' } as const; // 타입: { readonly k: 'DESC' }
```

- `const` 변수는 값이 바뀌지 않으니 리터럴 그대로 추론됨
- `let` 이나 객체 속성은 나중에 바뀔 수 있으니 `string` 으로 넓혀짐
- `{ k: string }` 은 `{ k: 'ASC' | 'DESC' }` 자리에 들어가지 못함 → 타입 오류
- 해결: 선언에 타입을 붙이거나(`const c: { k: SortOrder } = ...`) `as const` 사용

# any

- 타입 검사를 **끄는** 타입
- 오타(`date.splt(...)`)도, 다른 종류 값이 섞여 들어오는 것도 모두 통과시킴
- `any` 가 있으면 "tsc 오류 0건"이 아무것도 보장하지 않음

> ### **unknown**
> - "무엇인지 모름"을 뜻하는 타입
> - `any` 와 달리 쓰기 전에 반드시 종류를 확인(좁히기)해야 함

# 유니언 타입과 타입 좁히기 (narrowing)

- 한 값에 여러 종류가 올 수 있으면 유니언(`|`)으로 모두 적음
- 예: 날짜가 서버에서는 문자열, 달력 입력에서는 숫자(epoch), 없으면 `null`

```ts
interface Item {
  dueDate: string | number | null;
}
```

- 유니언 값은 **모든 경우에 안전한 연산만** 바로 쓸 수 있음
- 특정 종류에만 있는 메서드(`split`)를 쓰려면 먼저 좁혀야 함

```ts
const date = typeof item.dueDate === 'string' ? item.dueDate.split(' ')[0] : '-';
```

- `typeof x === 'string'` 검사 이후에는 TS가 `x` 를 `string` 으로 취급함

## 구별된 유니언 (discriminated union)

```ts
type Action =
  | { type: 'search'; value: string }
  | { type: 'page'; value: number };

const reducer = (state: State, action: Action) => {
  switch (action.type) {
    case 'search':
      // 여기서 action.value 는 string
      break;
    case 'page':
      // 여기서 action.value 는 number
      break;
  }
};
```

- 공통 필드(`type`)의 값으로 나머지 필드의 타입이 정해짐

# null과 undefined

| | 뜻 | Python |
|---|---|---|
| `null` | 키는 있는데 값이 없음 | `{"date": None}` |
| `undefined` | 키 자체가 없음 / 아직 값을 넣지 않음 | 키가 없어서 `.get()` 이 `None` 을 돌려주는 경우 |

- 서버 응답의 "값 없음"은 보통 `null` 로 옴 → 타입에 `| null` 을 적어야 함

> 주의 사항
> - `const` · `let` 은 **블록 `{}` 스코프**임. if 안에서 만든 변수는 `}` 밖에서 사라짐 (Python과 다름)
> - `const f = () => {...}` 는 함수를 만들 뿐 실행하지 않음. JSX에 `{f}` 를 넣으면 타입 오류, `{f()}` 로 호출해야 함
> - 타입 오류 메시지는 들여쓰기된 **맨 아래 줄**이 핵심 원인인 경우가 많음
> - 자주 보는 오류: TS2322(이 타입은 저 자리에 못 들어감), TS2339(그 속성이 없음), TS2305(모듈에 그 export가 없음)
> - 타입을 사실보다 좁게 적으면 `any` 와 같은 위험이 있음. 보관 · 전달하는 곳은 사실대로 넓게, 꼭 필요한 곳에서만 좁힘
