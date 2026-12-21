리렌더링은 언제 일어나며, useEffect 의존성 배열은 무슨 역할을 하나요?

---

# 렌더링 (Rendering)

- **컴포넌트 함수를 다시 호출하는 것**
- 함수 몸통 전체가 처음부터 다시 실행되고, 반환한 JSX로 화면을 갱신함

## 리렌더링이 일어나는 경우

1. 자기 상태가 바뀜 (`setState`, `dispatch`)
2. 부모가 다시 그려지면서 넘겨받은 props가 바뀜
3. `useSelector` 로 구독한 Redux store 값이 바뀜

## 함수가 매번 다시 실행되는데 값은 어떻게 기억하나요?

- 일반 변수(`let count = 0`)는 렌더링마다 처음 값으로 돌아감
- `useState` · `useReducer` 로 만든 값만 React가 따로 보관해 두었다가 돌려줌

```tsx
const Counter = () => {
  let plain = 0;
  const [count, setCount] = useState(0);

  return (
    <button onClick={() => { plain += 1; setCount(count + 1); }}>
      {plain} / {count}
    </button>
  );
};
```

- 버튼을 누르면 `count` 는 1, 2, 3… 으로 늘지만 `plain` 은 계속 0

> ### **hooks**
> - `use` 로 시작하는 React 함수 (`useState`, `useEffect`, `useReducer` …)
> - 컴포넌트 함수 안의 최상단에서만 호출해야 함 (if · for 안에서 호출하면 안 됨)

# useEffect

- 렌더링이 끝난 **뒤에** 실행할 일을 등록함
- 주로 API 요청, 타이머, 이벤트 등록처럼 화면 그리기 밖의 일(부수 효과, side effect)에 씀

```tsx
useEffect(() => {
  fetchProducts(keyword);
}, [keyword]);
```

## 의존성 배열

| 쓰는 법 | 실행 시점 |
|---|---|
| `[keyword]` | 처음 나타날 때 + `keyword` 가 바뀔 때마다 |
| `[]` | 처음 나타날 때 한 번만 |
| 배열 생략 | **렌더링될 때마다** |

- 백엔드로 비유하면 "이 값이 바뀌었을 때만 실행하는 트리거"

```mermaid
flowchart LR
    A[입력창에 검색어 입력<br/>Enter] --> B[setKeyword]
    B --> C[부모 다시 렌더링]
    C --> D[자식 props 변경]
    D --> E[useEffect 실행<br/>deps: keyword]
    E --> F[API 요청]
    F --> G[setState 응답 저장]
    G --> H[목록 다시 렌더링]
```

## 의존성 배열을 지우면?

- effect 안에서 상태를 바꾸면 무한 반복이 생김
- effect 실행 → `setState` → 다시 렌더링 → effect 실행 → `setState` → …
- 결과: API 요청이 끝없이 나감

# 렌더링과 effect는 다른 것

- `[]` 로 바꾸면 **요청만** 처음 한 번으로 줄어듦
- 렌더링은 계속 일어남 (입력창에 글자는 그대로 보임)

## 컴포넌트가 사라졌다가 다시 나타나는 경우

- 조건부 렌더링(`{isProduct && <ProductList />}`)으로 컴포넌트가 화면에서 빠졌다가 다시 들어오면 **처음 나타난 것**으로 취급됨
- 상태는 초기값으로 돌아가고, `[]` effect도 다시 실행됨
- 값이 바뀌지 않았는데 요청이 나갔다면 이 경우인지 확인

> 주의 사항
> - ESLint 규칙 `react-hooks/exhaustive-deps` 는 effect 안에서 쓰는 값이 배열에 빠졌는지 알려 줌
> - 프로젝트에서 이 규칙을 꺼 두었다면, 어떤 값에 반응해야 하는지 직접 따져야 함
> - 같은 값으로 상태를 다시 설정하면(`'' → ''`) effect는 다시 실행되지 않음
