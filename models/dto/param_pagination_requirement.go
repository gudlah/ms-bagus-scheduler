package dto

type ParamPaginationRequirement struct {
	Kosong           interface{}
	Data             interface{}
	JumlahDataTampil int
	Page             int
	Limit            int
	TotalData        int
}
