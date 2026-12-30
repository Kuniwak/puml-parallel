"""The wording of the specification, docs/*_ja.md and the comments of common/infinite/*_Spec.thy: the criteria of
.claude/rules/spec-documents.md that a machine can check."""
import glob
import json
import os
import re
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
DOCS = os.path.dirname(HERE)

# One term for one concept: (pattern of another term, the term).
TERMS = [
    (r"利用者|書き手", "ユーザー"),
    (r"(?<!言語)(?<!自然言語の)グルー(?!メソッド)", "言語グルー"),
    (r"(?<![\w`\"/.-])glue(?![\w`\"/.-])(?! \|)", "言語グルー"),
    (r"被演算子", "オペランド"),
    (r"同期の集合", "同期集合"),
    (r"隠蔽の集合", "隠蔽集合"),
    (r"送る式|送る値", "送信式"),
    (r"CSDF のツール", "CSDF ツール"),
    (r"例えば", "たとえば"),
    (r"アダプタ(?!ー)", "アダプター"),
    (r"e\.g\.", "例："),
]
# Words that leave the reader without the thing they point at, or that this project does not use.
BANNED = [r"前述|後述|上述|前者|後者|以下の通り|次の通り", r"運[ばびぶべぼん]", r"辺を取", r"もし"]


def read(pattern):
    out = {}
    for path in sorted(glob.glob(os.path.join(DOCS, *pattern.split("/")))):
        with open(path, encoding="utf-8") as f:
            out[os.path.basename(path)] = f.read()
    return out


def prose(text):
    """(line number, line) of the lines outside the code blocks."""
    fenced = False
    for n, line in enumerate(text.split("\n"), 1):
        if line.startswith("```"):
            fenced = not fenced
        elif not fenced:
            yield n, line


def anchor(heading):
    h = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", heading).replace("`", "").strip().lower()
    return re.sub(r"[^\w\- ]", "", h).replace(" ", "-")


class TestSpecDocuments(unittest.TestCase):
    def setUp(self):
        self.docs = read("*_ja.md")
        self.specs = read("validation/common/infinite/*_Spec.thy")

    def test_the_files_are_found(self):
        self.assertGreater(len(self.docs), 15)
        self.assertGreater(len(self.specs), 5)

    def test_one_term_names_one_concept(self):
        bad = [f"{f}:{n}: {m[0]} -> {term}" for f, t in {**self.docs, **self.specs}.items()
               for n, line in enumerate(t.split("\n"), 1) for pattern, term in TERMS for m in [re.search(pattern, line)] if m]
        self.assertEqual([], bad)

    def test_no_word_points_outside_its_sentence(self):
        bad = [f"{f}:{n}: {m[0]}" for f, t in {**self.docs, **self.specs}.items()
               for n, line in enumerate(t.split("\n"), 1) for p in BANNED for m in [re.search(p, line)] if m]
        self.assertEqual([], bad)

    def test_a_sentence_ends_with_a_full_stop(self):
        bad = [f"{f}:{n}: {line[-30:]}" for f, t in self.docs.items() for n, line in prose(t)
               if re.search(r"[：:、]$", line) or re.match(r"[^#|\-*\s\d<`\[].*[ぁ-んァ-ヶ一-龠）)`]$", line)]
        self.assertEqual([], bad)

    def test_the_first_paragraph_of_a_section_does_not_end_with_a_noun(self):
        noun = r"(ツール|プロセス|ドライバー|課題|ファイル|コンポーネント|総称|名前|条件|コマンド|値|型)。(\[.*\]\(.*\) を参照。)?$"
        bad = [f"{f}:{n}: {line[-40:]}" for f, t in self.docs.items() if f != "GLOSSARY_ja.md" for n, line in prose(t)
               if not line.startswith(("|", "*", "-", " ")) and not re.match(r"\d+\. ", line) and re.search(noun, line)]
        self.assertEqual([], bad)

    def test_a_section_starts_with_a_sentence(self):
        bad = []
        for f, t in self.docs.items():
            lines = [(n, line) for n, line in enumerate(t.split("\n"), 1) if line.strip()]
            headings = {n for n, line in prose(t) if re.match(r"#+ ", line)}
            bad += [f"{f}:{n}: {line}" for (n, line), (_, after) in zip(lines, lines[1:])
                    if n in headings and re.match(r"#+ |```|\||[*-] |\d+\. ", after)]
        self.assertEqual([], bad)

    def test_sections_are_set_off_by_two_blank_lines(self):
        bad = [f"{f}: {m[0].count(chr(10)) - 1} blank lines before {m[1]}" for f, t in self.docs.items()
               for m in re.finditer(r"\n\n\n\n+([^\n]*)", t)]
        self.assertEqual([], bad)

    def test_links_reach_a_file_and_a_heading(self):
        heads = {}
        for f, t in self.docs.items():
            seen, heads[f] = {}, set()
            for _, line in prose(t):
                if re.match(r"#+ ", line):
                    a = anchor(line.lstrip("#"))
                    heads[f].add(a if a not in seen else f"{a}-{seen[a]}")
                    seen[a] = seen.get(a, 0) + 1
        bad = []
        for f, t in self.docs.items():
            for n, line in prose(t):
                for target in re.findall(r"\]\(([^)\s]+)\)", line):
                    if re.match(r"https?:", target):
                        continue
                    path, _, head = target.partition("#")
                    if path and not os.path.exists(os.path.join(DOCS, path)):
                        bad.append(f"{f}:{n}: no file {target}")
                    elif head and (path or f) in heads and head not in heads[path or f]:
                        bad.append(f"{f}:{n}: no heading {target}")
        self.assertEqual([], bad)

    def test_no_diagram_leaves_its_expressions_to_the_natural_language(self):
        bad = [f"{f}: {m[1]}" for f, t in self.docs.items() for m in re.finditer(r"^@startuml (\w+)\n' CSDF-LANG[^\n]* (?:ja|en)\b", t, re.M)]
        self.assertEqual([], bad)

    def test_json_examples_are_json(self):
        bad = []
        for f, t in self.docs.items():
            for m in re.finditer(r"^```json\n(.*?)^```", t, re.M | re.S):
                try:
                    json.loads(m[1])
                except ValueError as e:
                    bad.append(f"{f}:{t[:m.start()].count(chr(10)) + 1}: {e}")
        self.assertEqual([], bad)


if __name__ == "__main__":
    unittest.main()
