SPA와 클라이언트 라우팅은 어떻게 동작하나요?

---

# SPA (Single Page Application)

- HTML 페이지를 하나만 받아 두고, 이후 화면 전환은 **JS가 화면 조각만 갈아 끼우는** 방식
- 메뉴를 눌러 URL이 바뀌어도 서버에 새 HTML을 요청하지 않음
- 데이터가 필요할 때만 API(JSON)를 따로 요청함

| 방식 | 화면 전환 시 |
|---|---|
| 전통적인 서버 렌더링 (Flask + Jinja) | 서버가 새 HTML을 만들어 보냄 |
| SPA (React) | 브라우저의 JS가 URL을 보고 맞는 컴포넌트를 그림 |

> ### **클라이언트 라우팅**
> - URL과 화면(컴포넌트)의 짝을 **브라우저 쪽 JS**가 관리하는 것
> - React에서는 주로 `react-router` 라이브러리를 사용

# 라우트 정의

- 라우트 = URL 패턴 → 화면(컴포넌트)
- Flask의 `@app.route('/products')`, `api.add_resource(...)` 와 같은 역할

```tsx
import { useRoutes } from 'react-router-dom';

const Router = () =>
  useRoutes([
    {
      path: '/main',
      element: <MainLayout />,
      children: [
        { path: 'products', element: <ProductPage /> },
        { path: 'products/:productId', element: <ProductDetailPage /> },
      ],
    },
  ]);
```

## 경로 변수

- `:productId` 는 Flask의 `/products/<int:product_id>` 와 같음
- 컴포넌트 안에서 `useParams()` 로 꺼냄

```tsx
const ProductDetailPage = () => {
  const { productId } = useParams();
  return <div>{productId}번 상품</div>;
};
```

- URL에서 꺼낸 값은 항상 **문자열**임. 숫자로 쓰려면 변환이 필요

# 중첩 라우트와 Outlet

- 바깥 레이아웃(메뉴, 탭)은 그대로 두고 안쪽 내용만 바꾸고 싶을 때 사용
- `children` 으로 라우트를 중첩하고, 부모 레이아웃에 `<Outlet />` 을 둠
- `<Outlet />` = 자식 화면이 끼워지는 자리 (Jinja의 `{% block content %}` 와 같은 역할)

```tsx
const MainLayout = () => (
  <div>
    <nav>공통 메뉴</nav>
    <Outlet />
  </div>
);
```

- `/main/products` 접속 → `MainLayout` 이 그려지고, 그 안의 `<Outlet />` 자리에 `ProductPage` 가 들어감

# 새 페이지를 추가하는 순서

1. 페이지 컴포넌트를 만듦
2. 페이지를 export 함 (폴더별 `index.ts` 에서 다시 export 하는 구조라면 그 단계도 모두 거침)
3. 라우트 목록에 `path` 와 `element` 를 추가함
4. 메뉴·탭이 배열로 관리된다면 그 배열에도 항목을 추가함

> 주의 사항
> - export 단계 중 하나가 빠지면 import 오류(TS2305: 모듈에 그 이름이 없음)가 남
> - 타입 오류는 오류가 난 줄이 아니라 **값이 정의된 곳**을 고쳐야 하는 경우가 많음
> - SPA는 서버가 모든 URL에 같은 `index.html` 을 돌려줘야 새로고침해도 화면이 뜸 (nginx `try_files` 설정 등)
