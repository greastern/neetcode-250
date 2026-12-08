package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// export turns your saved interviews into fine-tuning files for MLX (mlx_lm.lora) or any
// trainer that reads chat JSONL:
//
//	interviews/train/interviewer_sft/{train,valid}.jsonl  interviews you rated 4-5 for realism
//	interviews/train/grader_sft/{train,valid}.jsonl       grades you marked "right"
//	interviews/train/grader_dpo/{train,valid}.jsonl       grades you corrected: chosen = your
//	                                                      scores, rejected = the model's
//
// Each folder is a data directory in the layout mlx_lm.lora expects (--data <folder>).
//
//	interviews/train/answer_sft/{train,valid}.jsonl       the graded reference answers, plus your
//	                                                      scored answers that passed every check
//	interviews/train/answer_dpo/{train,valid}.jsonl       chosen = the strict, evidenced grade;
//	                                                      rejected = a generous one (including
//	                                                      every time the rules corrected the model)
func export(out io.Writer) error {
	files, _ := filepath.Glob("interviews/data/*.json")
	var sft, gsft, dpo []any
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var r Record
		if err := json.Unmarshal(b, &r); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if r.Realism >= 4 {
			msgs := make([]Message, 0, len(r.Messages))
			for _, m := range r.Messages {
				m.Content = strings.TrimSpace(m.Content)
				msgs = append(msgs, m)
			}
			sft = append(sft, map[string]any{"messages": msgs})
		}
		if len(r.GraderIn) == 2 && r.GraderRaw != "" {
			switch {
			case r.GradeCheck == "right":
				gsft = append(gsft, map[string]any{"messages": append(append([]Message{}, r.GraderIn...),
					Message{Role: "assistant", Content: r.GraderRaw})})
			case len(r.MyScores) > 0 && r.Grade != nil:
				better := *r.Grade
				better.Scores = map[string]DimScore{}
				for k, v := range r.Grade.Scores {
					if mine, ok := r.MyScores[k]; ok {
						v.Score = mine
					}
					better.Scores[k] = v
				}
				if r.MyReason != "" {
					better.Flaws = append([]string{r.MyReason}, better.Flaws...)
				}
				chosen, _ := json.Marshal(better)
				dpo = append(dpo, map[string]any{"system": r.GraderIn[0].Content, "prompt": r.GraderIn[1].Content,
					"chosen": string(chosen), "rejected": r.GraderRaw})
			}
		}
	}
	sets := map[string][]any{"interviewer_sft": sft, "grader_sft": gsft, "grader_dpo": dpo}
	if packs, err := loadPacks(); err == nil {
		sets["answer_sft"], sets["answer_dpo"] = answerTrainingRows(".", packs)
	}
	names := make([]string, 0, len(sets))
	for name := range sets {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		rows := sets[name]
		dir := filepath.Join("interviews/train", name)
		must(os.MkdirAll(dir, 0o755))
		nValid := len(rows) / 10
		if err := writeJSONL(filepath.Join(dir, "train.jsonl"), rows[nValid:]); err != nil {
			return err
		}
		if err := writeJSONL(filepath.Join(dir, "valid.jsonl"), rows[:nValid]); err != nil {
			return err
		}
		fmt.Fprintf(out, "  %-16s %3d examples\n", name, len(rows))
	}
	fmt.Fprintln(out, "Wrote interviews/train/. See docs/TRAINING.md for what each set is for and how to train on it.")
	return nil
}

func writeJSONL(path string, rows []any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return nil
}
