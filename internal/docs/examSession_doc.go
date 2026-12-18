package docs

import "latih.in-be/internal/model"

var examSessionDocs = []ep{
	{method: "POST", path: "/exam-session/", tag: "exam-session", summary: "Mulai sesi ujian", json: model.ExamSession{}, res: ok[model.ExamSession]()},
	{method: "GET", path: "/exam-session/", tag: "exam-session", summary: "Daftar sesi ujian", roles: adminLecturer, params: withPage(qi("exam_id", false)), res: lst[model.SessionResponse]()},
	{method: "GET", path: "/exam-session/id", tag: "exam-session", summary: "Ambil sesi berdasarkan ID", params: p(qi("id", true)), res: ok[model.SessionResponse]()},
	{method: "GET", path: "/exam-session/user", tag: "exam-session", summary: "Daftar sesi milik user yang login", params: page, res: lst[model.SessionResponse]()},
	{method: "GET", path: "/exam-session/score", tag: "exam-session", summary: "Skor sesi", params: p(qi("id", true), qi("user_id", true)), res: ok[model.ScoreResponse]()},
	{method: "POST", path: "/exam-session/check", tag: "exam-session", summary: "Cek apakah user boleh melanjutkan sesi", params: p(qi("id", true), qi("exam_id", true)), res: ok[string]()},
	{method: "PUT", path: "/exam-session/{id}", tag: "exam-session", summary: "Update sesi", roles: adminLecturer, params: p(pid()), json: model.UpdateExamSession{}, res: ok[model.SessionResponse]()},
	{method: "PUT", path: "/exam-session/{id}/no", tag: "exam-session", summary: "Update nomor soal saat ini", params: p(pid()), json: model.UpdateCurrNo{}, res: ok[any]()},
	{method: "PUT", path: "/exam-session/finish", tag: "exam-session", summary: "Selesaikan ujian", json: model.FinishExam{}, res: ok[model.FinishexamResponse]()},
	{method: "DELETE", path: "/exam-session/{id}", tag: "exam-session", summary: "Hapus sesi", roles: adminLecturer, params: p(pid()), res: ok[any]()},
}
