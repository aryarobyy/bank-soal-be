package docs

import "latih.in-be/internal/model"

var examDocs = []ep{
	{method: "POST", path: "/exam/", tag: "exam", summary: "Buat ujian", roles: adminLecturer, json: model.CreateExam{}, res: ok[model.CreateExam]()},
	{method: "GET", path: "/exam/", tag: "exam", summary: "Daftar ujian", params: page, res: lst[model.ExamResponse]()},
	{method: "GET", path: "/exam/id", tag: "exam", summary: "Ambil ujian berdasarkan ID", params: p(qi("id", true)), res: ok[model.ExamResponse]()},
	{method: "GET", path: "/exam/creator", tag: "exam", summary: "Daftar ujian berdasarkan pembuat", params: withPage(qi("creator_id", true)), res: ok[any]()},
	{method: "PUT", path: "/exam/{id}", tag: "exam", summary: "Update ujian", roles: adminLecturer, params: p(pid()), json: model.Exam{}, res: ok[model.ExamResponse]()},
	{method: "DELETE", path: "/exam/{id}", tag: "exam", summary: "Hapus ujian", roles: adminLecturer, params: p(pid()), res: ok[any]()},
	{method: "PUT", path: "/exam/q/add/{id}", tag: "exam", summary: "Tambah soal ke ujian", roles: adminLecturer, params: p(pid()), json: model.QuestionsPayload{}, res: ok[any]()},
	{method: "PUT", path: "/exam/q/replace/{id}", tag: "exam", summary: "Ganti soal pada ujian", roles: adminLecturer, params: p(pid()), json: model.QuestionsPayload{}, res: ok[any]()},
	{method: "DELETE", path: "/exam/q/{id}", tag: "exam", summary: "Hapus soal dari ujian", roles: adminLecturer, params: p(pid()), json: model.QuestionsPayload{}, res: ok[any]()},
}
