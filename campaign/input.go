package campaign

type GetCampaignDetailInput struct {
	ID int `uri:"id" binding:"required"` // menangkap uri parameter dari url yg contoh/1 | 2 | 3 <-- uri
}
