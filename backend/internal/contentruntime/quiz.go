package contentruntime

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

var ErrInvalidQuiz = errors.New("invalid quiz")

const (
	QuestionMultipleChoice = "multiple_choice"
	QuestionTrueFalse      = "true_false"
)

type QuizOption struct {
	ID   string
	Text string
}

type Question struct {
	ID          string
	Type        string
	Prompt      string
	Options     []QuizOption
	Answer      string
	Explanation string
}

type Quiz struct {
	ID        string
	LessonID  string
	Pass      int
	Questions []Question
	Editorial Editorial
}

type quizFile struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string         `yaml:"id"`
	Pass                 *int           `yaml:"pass"`
	Questions            []questionFile `yaml:"questions"`
}

type questionFile struct {
	ID          string       `yaml:"id"`
	Type        string       `yaml:"type"`
	Prompt      string       `yaml:"prompt"`
	Options     []optionFile `yaml:"options"`
	Answer      any          `yaml:"answer"`
	Explanation string       `yaml:"explanation"`
}

type optionFile struct {
	ID   string `yaml:"id"`
	Text string `yaml:"text"`
}

func trueFalseOptions() []QuizOption {
	return []QuizOption{{ID: "true", Text: "Verdadeiro"}, {ID: "false", Text: "Falso"}}
}

// loadQuizzes reads content/quizzes/*.yaml (optional directory) and links each
// quiz to the single lesson that references it.
func loadQuizzes(contentDir string, lessons map[string]Lesson) (map[string]Quiz, error) {
	files, err := filepath.Glob(filepath.Join(contentDir, "quizzes", "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("list quizzes in %s: %w", contentDir, err)
	}
	sort.Strings(files)

	quizzes := make(map[string]Quiz, len(files))
	for _, file := range files {
		quiz, err := parseQuizFile(file)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidQuiz, file, err)
		}
		if _, dup := quizzes[quiz.ID]; dup {
			return nil, fmt.Errorf("%w: %s: quiz id %q repeated", ErrInvalidQuiz, file, quiz.ID)
		}
		quizzes[quiz.ID] = quiz
	}

	lessonIDs := make([]string, 0, len(lessons))
	for id := range lessons {
		lessonIDs = append(lessonIDs, id)
	}
	sort.Strings(lessonIDs)

	for _, lessonID := range lessonIDs {
		quizID := lessons[lessonID].QuizID
		if quizID == "" {
			continue
		}
		quiz, ok := quizzes[quizID]
		if !ok {
			return nil, fmt.Errorf("%w: lesson %q references missing quiz %q", ErrInvalidQuiz, lessonID, quizID)
		}
		if quiz.LessonID != "" {
			return nil, fmt.Errorf("%w: quiz %q referenced by lessons %q and %q", ErrInvalidQuiz, quizID, quiz.LessonID, lessonID)
		}
		quiz.LessonID = lessonID
		quizzes[quizID] = quiz
	}

	for id, quiz := range quizzes {
		if quiz.LessonID == "" {
			return nil, fmt.Errorf("%w: quiz %q is not referenced by any lesson", ErrInvalidQuiz, id)
		}
	}
	return quizzes, nil
}

func parseQuizFile(path string) (Quiz, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Quiz{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	var file quizFile
	if err := dec.Decode(&file); err != nil {
		return Quiz{}, fmt.Errorf("parse: %w", err)
	}
	if file.ID == "" {
		return Quiz{}, errors.New("quiz id is empty")
	}
	if len(file.Questions) == 0 {
		return Quiz{}, errors.New("quiz has no questions")
	}
	editorial, err := parseEditorial(file.editorialFrontmatter)
	if err != nil {
		return Quiz{}, err
	}

	quiz := Quiz{ID: file.ID, Questions: make([]Question, 0, len(file.Questions)), Editorial: editorial}
	seen := make(map[string]struct{}, len(file.Questions))
	for i, qf := range file.Questions {
		q, err := parseQuestion(qf)
		if err != nil {
			return Quiz{}, fmt.Errorf("question %d (%q): %w", i+1, qf.ID, err)
		}
		if _, dup := seen[q.ID]; dup {
			return Quiz{}, fmt.Errorf("question id %q repeated", q.ID)
		}
		seen[q.ID] = struct{}{}
		quiz.Questions = append(quiz.Questions, q)
	}

	quiz.Pass = len(quiz.Questions)
	if file.Pass != nil {
		if *file.Pass < 1 || *file.Pass > len(quiz.Questions) {
			return Quiz{}, fmt.Errorf("pass %d outside 1..%d", *file.Pass, len(quiz.Questions))
		}
		quiz.Pass = *file.Pass
	}
	return quiz, nil
}

func parseQuestion(qf questionFile) (Question, error) {
	if qf.ID == "" {
		return Question{}, errors.New("question id is empty")
	}
	if qf.Prompt == "" {
		return Question{}, errors.New("prompt is empty")
	}
	if qf.Explanation == "" {
		return Question{}, errors.New("explanation is empty")
	}
	q := Question{ID: qf.ID, Type: qf.Type, Prompt: qf.Prompt, Explanation: qf.Explanation}

	switch qf.Type {
	case QuestionTrueFalse:
		if len(qf.Options) > 0 {
			return Question{}, errors.New("true_false must not list options")
		}
		answer, ok := qf.Answer.(bool)
		if !ok {
			return Question{}, errors.New("true_false answer must be true or false")
		}
		q.Options = trueFalseOptions()
		q.Answer = fmt.Sprintf("%t", answer)
	case QuestionMultipleChoice:
		if len(qf.Options) < 2 {
			return Question{}, errors.New("multiple_choice needs at least two options")
		}
		ids := make(map[string]struct{}, len(qf.Options))
		for _, of := range qf.Options {
			if of.ID == "" || of.Text == "" {
				return Question{}, errors.New("option missing id or text")
			}
			if _, dup := ids[of.ID]; dup {
				return Question{}, fmt.Errorf("option id %q repeated", of.ID)
			}
			ids[of.ID] = struct{}{}
			q.Options = append(q.Options, QuizOption{ID: of.ID, Text: of.Text})
		}
		answer, ok := qf.Answer.(string)
		if !ok {
			return Question{}, errors.New("multiple_choice answer must be an option id")
		}
		if _, ok := ids[answer]; !ok {
			return Question{}, fmt.Errorf("answer %q is not an option", answer)
		}
		q.Answer = answer
	default:
		return Question{}, fmt.Errorf("unknown type %q", qf.Type)
	}
	return q, nil
}

func (q Question) option(id string) (QuizOption, bool) {
	for _, o := range q.Options {
		if o.ID == id {
			return o, true
		}
	}
	return QuizOption{}, false
}

func (quiz Quiz) question(id string) (Question, bool) {
	for _, q := range quiz.Questions {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}
