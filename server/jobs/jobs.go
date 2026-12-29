package jobs

var All = []any{
	GenerateDrafts{},
	PrepareAIPractice{},
	FillPool{},
	ReadBook{},
	WriteLessons{},
	ImportPack{},
	CheckPacks{},
	ExplainPacks{},
	CheckAnswers{},
	PublishQuestions{},
	ReadPaper{},
	CutBooks{},
	MarkCQAnswer{},
	SolveSnap{},
	ScoreIELTSWriting{},
	ScoreIELTSSpeaking{},
	AnswerBoardQuestion{},
}

// StudentQueue holds the work a student is waiting for. The worker takes it before anything else.
const StudentQueue = "students"

// Queues are what the worker serves, the most urgent first.
var Queues = []string{StudentQueue, "default"}
