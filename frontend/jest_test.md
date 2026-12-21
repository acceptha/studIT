Jest로 단위 테스트를 작성하는 방법을 pytest와 비교해 설명해주세요.

---

# Jest

- JavaScript · TypeScript 테스트 도구
- Create React App 프로젝트에는 기본으로 들어 있음 (`yarn test`)

| Jest | pytest |
|---|---|
| `xxx.test.ts` 파일을 자동으로 찾음 | `test_xxx.py` 파일을 자동으로 찾음 |
| `describe('이름', () => {...})` | `class TestXxx:` (테스트 묶음) |
| `it('설명', () => {...})` | `def test_xxx():` (테스트 하나) |
| `expect(실제).toBe(기대)` | `assert 실제 == 기대` |
| `expect(obj).toEqual({...})` | 객체 · 배열 내용 비교 (`==`) |

# 예시: 바이트 크기를 글자로 바꾸는 함수

```ts
// formatBytes.ts
export const formatBytes = (bytes: number | null | undefined): string => {
  if (bytes === null || bytes === undefined || Number.isNaN(bytes) || bytes < 0) return '-';

  const KB = 1024;
  const MB = KB * 1024;

  if (bytes < KB) return `${Math.floor(bytes)} B`;
  if (bytes < MB) return `${(bytes / KB).toFixed(1)} KB`;
  return `${(bytes / MB).toFixed(1)} MB`;
};
```

```ts
// formatBytes.test.ts
import { formatBytes } from './formatBytes';

describe('formatBytes', () => {
  it('1KB 미만은 정수 + B', () => {
    expect(formatBytes(0)).toBe('0 B');
    expect(formatBytes(93)).toBe('93 B');
    expect(formatBytes(1023)).toBe('1023 B');
  });

  it('KB는 소수 1자리', () => {
    expect(formatBytes(1024)).toBe('1.0 KB');
    expect(formatBytes(1536)).toBe('1.5 KB');
  });

  it('값이 없거나 음수면 하이픈', () => {
    expect(formatBytes(null)).toBe('-');
    expect(formatBytes(-1)).toBe('-');
  });
});
```

- 화면 · 서버가 필요 없는 **순수 함수**(같은 입력 → 같은 출력)부터 테스트하면 쉬움

# 실행

```bash
yarn test --watchAll=false src/utils/formatBytes.test.ts
```

- `--watchAll=false` 가 없으면 파일 변경을 감시하는 모드로 들어가서 끝나지 않음
- CI에서는 `CI=true` 환경 변수를 주면 감시 모드가 꺼짐

```
PASS  src/utils/formatBytes.test.ts
Tests:       3 passed, 3 total
```

# 실패 메시지 읽기

```
expect(received).toBe(expected)

Expected: "93B"
Received: "93 B"
```

- **Expected** = 테스트에 적어 둔 기대값
- **Received** = 함수가 실제로 돌려준 값
- pytest의 `assert` 실패 시 좌변 · 우변을 보여 주는 것과 같음

> 주의 사항
> - 테스트가 실패하면 **코드가 틀렸는지, 기대값이 틀렸는지**부터 따짐. 테스트도 틀릴 수 있음
> - 이미 있는 케이스를 반복하지 말고 아직 없는 **경계값**(1023 · 1024 · 1536, 음수, null)을 고름
> - 테스트를 추가할 때는 코드를 보고 결과를 먼저 **예측**한 뒤 적고 돌려 봄
