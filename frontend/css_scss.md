CSS 선택자 · 명시도와 SCSS에 대해 설명해주세요.

---

# 스타일이 화면에 붙는 원리

- CSS는 **선택자(selector)**로 대상을 고르고, 그 대상에 스타일을 적용함
- HTML 요소에 붙은 `id` · `class` 이름과 선택자가 맞으면 스타일이 붙음

| 선택자 | 뜻 |
|---|---|
| `#summary` | `id="summary"` 인 요소 (화면에 하나) |
| `.title` | `class="title"` 인 요소 (여러 개 가능) |
| `.card .title` | `.card` **안에 있는** `.title` (자손 선택자) |
| `.icon.a` | `icon` 과 `a` 두 class를 **동시에** 가진 요소 |
| `.column:nth-child(3)` | 형제 중 3번째인 `.column` |

- React에서는 `class` 대신 `className` 속성을 씀

> ### **CSS는 전역이다**
> - React 컴포넌트 파일에서 `import './Card.scss'` 를 해도 그 CSS는 **앱 전체**에 적용됨
> - Python 모듈처럼 파일 안에만 갇히지 않음
> - 그래서 화면마다 고유한 `#id` 로 맨 바깥을 감싸서 다른 화면과 충돌하지 않게 함

# SCSS

- CSS를 편하게 쓰기 위한 확장 문법. 빌드할 때 `sass` 패키지가 일반 CSS로 바꿈

## 중첩 (nesting)

```scss
#product-summary {
  .info-column {
    .column {
      .title {
        font-size: 18px;
      }
    }
  }
}
```

- 위 코드는 CSS `#product-summary .info-column .column .title { font-size: 18px; }` 로 바뀜
- 파일 경로처럼 **바깥에서 안쪽으로 내려가는 주소**라고 보면 됨
- 새 요소를 같은 class 이름으로, 같은 id 상자 안에 만들면 스타일이 저절로 붙음

## `&` (부모 참조)

```scss
.column {
  &:nth-child(3) { flex: 2; }   // .column:nth-child(3)
  &.active { color: red; }      // .column.active
}
```

## mixin

```scss
@mixin ellipsis {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.title {
  @include ellipsis;
}
```

- 자주 쓰는 스타일 묶음을 함수처럼 정의하고 `@include` 로 불러 씀

# 명시도 (specificity)

- 한 요소에 여러 규칙이 걸리면 **더 구체적인 선택자**가 이김
- 대략 `id` > `class` · 가상 클래스(`:nth-child`) > 태그 순으로 점수가 높음
- 점수가 같으면 나중에 쓴 규칙이 이김

```scss
.column {
  .title { font-size: 18px; font-weight: 700; }   // 모든 칸
  &:nth-child(3) {
    .title { font-size: 14px; font-weight: 400; } // 3번째 칸만 덮어씀
  }
}
```

```python
style = {"size": 18, "weight": 700}
if index == 3:
    style.update(size=14, weight=400)
```

# 조건에 따라 class 붙이기: classnames

```tsx
import classNames from 'classnames';

<div className={classNames('type-icon', { [item.type]: item.type })} />
```

- `item.type` 이 `'a'` 면 `{ a: 'a' }` → 결과 class는 `"type-icon a"`
- 값이 비어 있으면(falsy) 그 class는 붙지 않음
- SCSS의 `.type-icon { &.a { ... } }` 와 짝을 이룸

# 스프라이트 이미지

- 아이콘 여러 개를 **큰 이미지 한 장**에 모아 두고, 위치만 바꿔서 하나씩 보여 주는 방식
- 이미지 요청이 한 번이면 되어서 빠름

```scss
.type-icon {
  width: 46px;
  height: 46px;
  background-image: url('/img/icons.svg');
  background-repeat: no-repeat;

  &.a { background-position: 0 -320px; }
  &.o { background-position: -49px -320px; }
}
```

- 46×46 창문으로 큰 그림의 일부만 보는 것과 같음

> 주의 사항
> - "같은 스타일이 붙었다"는 건 같은 **class**를 같은 **id 상자 안에서** 썼다는 뜻
> - 위치(`background-position`)를 지정하지 않으면 빈칸이 아니라 기본값 `0 0`, 즉 그림의 왼쪽 위가 보임
