프론트엔드에서 API를 호출하는 흐름과 개발 서버 프록시에 대해 설명해주세요.

---

# API 호출 흐름

```mermaid
sequenceDiagram
    participant C as 컴포넌트
    participant W as API 래퍼 (axios)
    participant P as 개발 서버 프록시
    participant B as 백엔드 (Flask)
    C->>W: 요청 파라미터 객체 전달
    W->>P: GET /api/v1/products?order={"price":"DESC"}
    P->>B: 같은 요청을 백엔드 주소로 전달
    B-->>P: JSON 응답
    P-->>W: JSON 응답
    W-->>C: 응답 데이터 → 상태(state) 저장
    Note over C: 상태가 바뀌면 화면을 다시 그림
```

1. 컴포넌트가 화면 상태(정렬, 필터, 검색어)로 요청 파라미터를 만듦
2. 공용 API 래퍼(axios 인스턴스)가 파라미터를 URL 쿼리 문자열로 바꿔 요청함
3. 개발 중에는 개발 서버 프록시가 요청을 백엔드로 넘김
4. 백엔드가 파라미터를 다시 객체로 풀어(역직렬화) 처리하고 JSON을 돌려줌
5. 응답을 상태에 저장하면 그 상태를 쓰는 화면이 다시 그려짐

> ### **axios**
> - 브라우저와 Node.js에서 쓰는 HTTP 클라이언트 라이브러리
> - Python의 `requests` 와 같은 역할

## 공용 API 래퍼를 쓰는 이유

- 인증 헤더, 기본 URL, 오류 처리, 파라미터 직렬화를 한 곳에서 처리함
- 화면마다 `axios` 를 직접 부르면 같은 처리가 여러 곳에 복사되어 어긋남
- 백엔드에서 DB 접속을 공용 모듈로 묶어 쓰는 것과 같은 이유

## 쿼리 파라미터 직렬화

- URL 쿼리는 문자열만 담을 수 있음
- `{ price: 'DESC' }` 같은 객체는 JSON 문자열로 바꿔서 보내야 함
- 백엔드는 받은 문자열을 다시 파싱해서 객체로 씀
- 프론트와 백엔드가 **같은 규칙으로** 직렬화 · 역직렬화해야 함

# 개발 서버 프록시

- 개발 중 프론트는 `localhost:3000`, 백엔드는 다른 주소에서 돌아감
- 출처(origin)가 달라서 브라우저가 응답을 막음 → [CORS](../network/cors.md) 문제
- 개발 서버가 `/api` 로 시작하는 요청을 대신 백엔드로 넘겨 주면, 브라우저 입장에서는 같은 출처(`localhost:3000`)에 요청한 것이 됨

```js
// src/setupProxy.js (Create React App)
const { createProxyMiddleware } = require('http-proxy-middleware');

module.exports = (app) => {
  app.use('/api', createProxyMiddleware({ target: 'https://backend.example.com', changeOrigin: true }));
};
```

- nginx의 리버스 프록시와 같은 원리
- 운영 환경에서는 보통 nginx가 같은 역할을 함 (정적 파일과 `/api` 를 같은 도메인에서 제공)

# 브라우저 개발자 도구로 확인하기

- **Network 탭**에서 요청 하나를 누르면 다음을 볼 수 있음
  - Headers: 요청 URL, 메서드, 상태 코드
  - Payload: 보낸 쿼리 파라미터
  - Preview / Response: 받은 JSON
- 프론트 파라미터 이름 ↔ 백엔드에서 읽는 이름을 짝지어 보면 흐름이 한 번에 이해됨

> 주의 사항
> - 같은 기본값(예: 기본 정렬 `{ price: 'DESC' }`)을 여러 파일에 복사해 두면 한 곳만 바꿨을 때 어긋남
> - 이런 값은 상수 하나로 만들고 여러 곳에서 가져다 씀
> - 백엔드는 정렬 키를 허용 목록으로 검사해야 함 (클라이언트가 보낸 키를 그대로 SQL에 넣으면 SQL Injection 위험)
