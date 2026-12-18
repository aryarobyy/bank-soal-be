package docs

import "latih.in-be/internal/model"

type questionForm struct {
	SubjectID    int    `json:"subject_id"`
	CreatorID    int    `json:"creator_id"`
	QuestionText string `json:"question_text"`
	Difficulty   string `json:"difficulty" enum:"easy,medium,hard"`
	Answer       string `json:"answer,omitempty"`
	Score        int    `json:"score"`
	Options      string `json:"options" doc:"JSON array of option, contoh: [{\"option_label\":\"A\",\"option_text\":\"...\",\"is_correct\":true}]"`
	ImgDelete    bool   `json:"img_delete,omitempty" doc:"Hanya saat update"`
	Image        string `json:"image,omitempty" format:"binary" doc:"Gambar soal"`
}

var questionDocs = []ep{
	{method: "POST", path: "/question/", tag: "question", summary: "Buat soal beserta pilihan jawaban", roles: adminLecturer, form: questionForm{}, res: ok[model.QuestionResponse]()},
	{method: "GET", path: "/question/", tag: "question", summary: "Daftar soal", params: page, res: lst[model.QuestionResponse]()},
	{method: "GET", path: "/question/id", tag: "question", summary: "Ambil soal berdasarkan ID", params: p(qi("id", true)), res: ok[model.QuestionResponse]()},
	{method: "PUT", path: "/question/{id}", tag: "question", summary: "Update soal", roles: adminLecturer, params: p(pid()), form: questionForm{}, res: ok[model.QuestionResponse]()},
	{method: "DELETE", path: "/question/{id}", tag: "question", summary: "Hapus soal", roles: adminLecturer, params: p(pid()), res: ok[any]()},
	{method: "POST", path: "/question/json", tag: "question", summary: "Impor soal dari file JSON", roles: adminLecturer, form: fileForm{}, res: ok[any]()},
	{method: "GET", path: "/question/exam", tag: "question", summary: "Soal berdasarkan ujian", params: withPage(qi("exam_id", true)), res: lst[model.QuestionResponse]()},
	{method: "GET", path: "/question/diff", tag: "question", summary: "Soal berdasarkan tingkat kesulitan", params: withPage(qs("diff", true)), res: lst[model.QuestionResponse]()},
	{method: "GET", path: "/question/creator", tag: "question", summary: "Soal berdasarkan pembuat", params: withPage(qi("creator_id", true)), res: lst[model.QuestionResponse]()},
	{method: "GET", path: "/question/subject", tag: "question", summary: "Soal berdasarkan mata kuliah", params: withPage(qi("subject_id", true)), res: lst[model.QuestionResponse]()},
	{method: "GET", path: "/question/random", tag: "question", summary: "Soal acak", params: p(qi("total", true), qi("subject_id", false), qi("creator_id", false)), res: arr[model.QuestionResponse]()},
	{method: "GET", path: "/question/creator/subject", tag: "question", summary: "Soal berdasarkan pembuat dan mata kuliah", params: withPage(qi("creator_id", true), qi("subject_id", true)), res: lst[model.QuestionResponse]()},
	{method: "GET", path: "/question/creator/diff", tag: "question", summary: "Soal berdasarkan pembuat dan kesulitan", params: withPage(qi("creator_id", true), qs("diff", true)), res: lst[model.QuestionResponse]()},
}
