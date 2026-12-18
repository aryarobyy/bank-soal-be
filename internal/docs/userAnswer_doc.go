package docs

import "latih.in-be/internal/model"

var userAnswerDocs = []ep{
	{method: "POST", path: "/user-answer/", tag: "user-answer", summary: "Simpan jawaban", json: model.UserAnswer{}, res: ok[any]()},
	{method: "GET", path: "/user-answer/", tag: "user-answer", summary: "Daftar jawaban", params: page, res: lst[model.UserAnswerResponse]()},
	{method: "GET", path: "/user-answer/id", tag: "user-answer", summary: "Ambil jawaban berdasarkan ID", params: p(qi("id", true)), res: ok[model.UserAnswerResponse]()},
	{method: "GET", path: "/user-answer/session", tag: "user-answer", summary: "Jawaban berdasarkan sesi", params: withPage(qi("session_id", true)), res: lst[model.UserAnswerResponse]()},
	{method: "GET", path: "/user-answer/question", tag: "user-answer", summary: "Jawaban berdasarkan soal", params: withPage(qi("question_id", true)), res: lst[model.UserAnswerResponse]()},
	{method: "GET", path: "/user-answer/user", tag: "user-answer", summary: "Jawaban user pada satu sesi", params: withPage(qi("user_id", true), qi("session_id", true)), res: lst[model.UserAnswerResponse]()},
	{method: "DELETE", path: "/user-answer/{id}", tag: "user-answer", summary: "Hapus jawaban", roles: adminLecturer, params: p(pid()), res: ok[any]()},
}
