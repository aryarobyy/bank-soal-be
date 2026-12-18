package docs

import "latih.in-be/internal/model"

var subjectDocs = []ep{
	{method: "POST", path: "/subject/", tag: "subject", summary: "Buat mata kuliah", roles: adminLecturer, json: model.Subject{}, res: ok[model.Subject]()},
	{method: "GET", path: "/subject/", tag: "subject", summary: "Daftar mata kuliah", params: page, res: lst[model.SubjectResponse]()},
	{method: "GET", path: "/subject/id", tag: "subject", summary: "Ambil mata kuliah berdasarkan ID", params: p(qi("id", true)), res: ok[model.SubjectResponse]()},
	{method: "GET", path: "/subject/code", tag: "subject", summary: "Ambil mata kuliah berdasarkan kode", params: p(qs("code", true)), res: ok[model.SubjectResponse]()},
	{method: "PUT", path: "/subject/", tag: "subject", summary: "Update mata kuliah", roles: adminLecturer, params: p(qi("id", true)), json: model.Subject{}, res: ok[model.SubjectResponse]()},
	{method: "DELETE", path: "/subject/{id}", tag: "subject", summary: "Hapus mata kuliah", roles: adminLecturer, params: p(pid()), res: ok[any]()},
}
