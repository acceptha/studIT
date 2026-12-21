전역 상태(Redux)와 지역 상태(useState · useReducer)의 차이에 대해 설명해주세요.

---

# 상태 (State)

- 화면이 기억하고 있어야 하는 값 (검색어, 정렬, 체크된 항목, 서버에서 받은 목록 등)
- 상태가 바뀌면 그 상태를 쓰는 컴포넌트가 다시 그려짐
- 상태는 **브라우저 탭의 메모리**에 있음. 새로고침하면 사라짐 (오래 보관하려면 localStorage · 서버에 저장)

# 전역 상태: Redux

- 앱 전체에 **상태 객체가 하나**(store) 있음
- 앱 최상단에 `<Provider store={store}>` 를 두면 어느 컴포넌트에서든 꺼내 쓸 수 있음

| Redux | 백엔드 비유 |
|---|---|
| store | 앱 전역 dict (또는 DB 하나) |
| slice | 그 안의 한 영역 (테이블 정의 + UPDATE 함수 묶음) |
| reducer | 상태를 바꾸는 유일한 함수 |
| action | "무엇을 바꿔라"는 요청 메시지 |
| dispatch | 요청을 보내는 것 |
| selector (`useSelector`) | 필요한 값만 꺼내 구독하는 것 (SELECT) |

```ts
const productSlice = createSlice({
  name: 'product',
  initialState: { order: { price: 'DESC' } as Order },
  reducers: {
    setOrder: (state, action: PayloadAction<Order>) => {
      state.order = action.payload;
    },
  },
});
```

```tsx
const order = useSelector((state: RootState) => state.product.order);
const dispatch = useDispatch();
dispatch(productActions.setOrder({ price: 'ASC' }));
```

# 지역 상태: useState · useReducer

- 컴포넌트 하나에 붙어 있는 상태
- 그 컴포넌트가 화면에서 사라지면(모달을 닫으면) 상태도 버려짐

```tsx
const [keyword, setKeyword] = useState('');
```

- 값이 하나면 `useState`, 관련된 값이 여러 개이고 바꾸는 방법이 여러 가지면 `useReducer`

```tsx
type Action =
  | { type: 'keyword'; value: string }
  | { type: 'select'; value: number[] };

const [state, setState] = useReducer(reducer, { keyword: '', selected: [] });
setState({ type: 'keyword', value: '키보드' });
```

# reducer라는 이름

- Python의 `functools.reduce` 에서 온 이름
- `(현재 상태, action) → 새 상태`
- action 목록을 처음 상태부터 차례로 "접어서" 지금 상태 하나를 만든다는 뜻

```python
from functools import reduce
state = reduce(reducer, actions, initial_state)
```

> ### **불변성 (immutability)**
> - React는 상태 객체가 **새 객체로 바뀌었는지**를 보고 다시 그릴지 판단함
> - 기존 객체를 직접 고치면 바뀐 것을 알아채지 못할 수 있음
> - `immer` 라이브러리의 `produce` 를 쓰면 직접 고치듯 써도 새 객체가 만들어짐 (Redux Toolkit의 `createSlice` 도 내부에서 사용)

# 어디에 둘지 정하는 기준

| 상태 | 위치 | 이유 |
|---|---|---|
| 목록 화면의 필터 · 정렬 | 전역 (Redux) | 다른 화면에 갔다 와도 유지되어야 함 |
| 모달 안에서 임시로 고른 항목 | 지역 (useReducer) | 모달을 닫으면 버려도 됨 |
| 입력 중인 검색어 | 지역 (useState) | 그 컴포넌트에서만 씀 |

# 지역 상태를 자식과 나누는 방법

- 지역 상태는 `useSelector` 로 꺼낼 수 없음 → **props로 내려줌**
- 자식에게 "상태 값 + 바꿔 달라고 부탁하는 함수(콜백)"를 같이 넘김
- 자식은 읽기만 하고, 바꿀 때는 콜백을 호출함

```tsx
const Parent = () => {
  const [selected, setSelected] = useState<number[]>([]);
  return <ProductPicker selected={selected} onChange={setSelected} />;
};
```

- 서로 다른 흐름(전역 목록과 모달의 지역 상태)을 이어 줄 때도 콜백을 씀
  - 예: 모달에서 저장한 뒤 `refresh()` 콜백을 불러 목록을 다시 요청함

> 주의 사항
> - 컴포넌트마다 reducer가 따로 있을 수 있음. 어느 reducer의 상태인지 먼저 구분해야 흐름이 보임
> - "이전" 버튼으로 돌아가는 화면에서는 이전 단계의 상태가 남아 있을 수 있음. 타입만 보지 말고 **화면 조작 순서**를 따라가야 보이는 값의 경로가 있음
