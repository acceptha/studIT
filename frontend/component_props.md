컴포넌트와 props에 대해 설명해주세요.

---

# 컴포넌트 (Component)

- 화면의 한 조각을 돌려주는 **함수**
- React 18에서는 함수형 컴포넌트 + hooks가 표준 (클래스 컴포넌트는 레거시)
- 큰 화면을 작은 컴포넌트로 나누고, 컴포넌트 안에서 다른 컴포넌트를 불러 조립함

```tsx
const ProductCard: React.FC<{ name: string; price: number }> = ({ name, price }) => {
  return (
    <div className="product-card">
      <div className="title">{name}</div>
      <div className="sub-title">{price.toLocaleString()}원</div>
    </div>
  );
};
```

> ### **JSX**
> - JS 안에 HTML처럼 생긴 문법을 쓰는 확장 문법
> - 빌드할 때 `React.createElement(...)` 호출로 바뀜
> - 즉, JSX는 문자열이 아니라 "화면 조각을 설명하는 객체"

## 백엔드와 비교

| React | 백엔드 |
|---|---|
| 컴포넌트 | 화면 조각을 만드는 함수 (Jinja 매크로와 비슷) |
| props | 함수의 인자 |
| `React.FC<{ name: string }>` | 인자 타입 힌트 (`def card(name: str)`) |
| 컴포넌트 안에서 다른 컴포넌트 사용 | 함수 안에서 다른 함수 호출 |

# props

- 부모 컴포넌트가 자식 컴포넌트에게 넘기는 값
- **위(부모) → 아래(자식) 한 방향**으로만 흐름
- 자식은 props를 읽기만 하고 직접 바꾸지 않음
- props 이름은 **받는 쪽(자식)이 정함**. 부모는 그 이름에 맞춰 넘김

```tsx
const ProductList = () => {
  const products = [
    { id: 1, name: '키보드', price: 50000 },
    { id: 2, name: '마우스', price: 30000 },
  ];

  return (
    <div>
      {products.map((p) => (
        <ProductCard key={p.id} name={p.name} price={p.price} />
      ))}
    </div>
  );
};
```

- `products.map(...)` 으로 배열을 컴포넌트 목록으로 바꿈 (Python 리스트 컴프리헨션과 비슷)
- `key` 는 React가 목록의 각 항목을 구분하는 값. 다시 그릴 때 어느 항목이 바뀌었는지 비교하는 데 씀

## 값이 여러 단계를 거쳐 내려가는 경우

- 목록 → 상세 페이지 → 상세 요약 영역처럼 값이 여러 컴포넌트를 거쳐 전달됨
- 각 단계에서 이름이 바뀔 수 있음 (`detail` 로 받아서 `data` 로 넘기는 식)
- 값의 출처를 찾으려면 **props 이름을 따라 부모 방향으로 거슬러 올라가야** 함

# 새 화면 조각을 추가할 때

- 이미 있는 구조(클래스 이름, 태그 구성)를 그대로 따르면 기존 스타일이 저절로 붙음
- 같은 값은 화면마다 같은 이름으로 표시 (한 곳은 "만료일", 다른 곳은 "종료일"처럼 섞지 않음)

> 주의 사항
> - JSX 안의 공백: 같은 줄에 쓴 `<div> {x} </div>` 의 앞뒤 공백은 실제로 화면에 출력됨
> - 줄바꿈이 섞인 공백은 버려짐
> - `React.FC` 타입을 쓰면 컴포넌트는 JSX 요소를 반환해야 함. 문자열만 반환하면 타입 오류(TS2786)가 날 수 있음
