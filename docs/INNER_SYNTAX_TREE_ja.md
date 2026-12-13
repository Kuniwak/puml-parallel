# 内部構文木（IST）

内部構文木（Inner Syntax Tree; IST）とは、ツールが図を合成するときに生成する述語を表す構文木である。
ツールは IST を言語グルーの render に渡し、その言語の表現に文字列化させる。
ツールは言語固有の表現に依存しない。

```typescript
type IST = Opaque | Conjunction | Let | Ident | MemberAccess | Subscript;

type Opaque = {"type": "OPAQUE"; "content": string};
type Conjunction = {"type": "CONJUNCTION"; "operands": IST[]};
type Let = {"type": "LET"; "ident": string; "binding": IST; "body": IST };
type Ident = {"type": "CHANNEL_PARAM"; "name": string} |
             {"type": "PRE_STATE_VAR"; "name": string} |
             {"type": "POST_STATE_VAR"; "name": string};
type MemberAccess = {"type": "MEMBER_ACCESS"; "expr": IST; "member_name": string};
type Subscript = {"type": "SUBSCRIPT"; "expr": IST; "index": IST};
```

| 種類            | 型             | 意味                                                             |
|:---------------:|:--------------:|:----------------------------------------------------------------:|
| `opaque`        | `Opaque`        | 不透明述語。ツールは中身を読まない。                             |
| `conjunction`   | `Conjunction`  | 連言。                                                           |
| `let`           | `Let`          | 束縛。                                                           |
| `ident`         | `Ident`        | 識別子。チャネルパラメータまたは事前・事後の状態変数のいずれか。 |
| `member_access` | `MemberAccess` | メンバーアクセス。                                               |
| `subscript`     | `Subscript`    | 添字アクセス。                                                   |

`opaque` の文字列は、図に書かれた表現のまま render に渡す。
render は `opaque` の文字列を書き換えない。

なお、`opaque` の内部に連言や識別子などが隠れうる。
そのため、`parse` → `render` の round-trip はバイト列として一致するが、`render` → `parse` の round-trip は構文木として一致しないことがある（不透明だった部分が構文解析されうる）。
ただし、どちらの round-trip でも、各言語における表示的意味論の表示があるなら（英語/日本語は一位に定まらないのでその限りではない）その表示は変わらない。
