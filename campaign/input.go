package campaign

import "be-adstartup/user"

type GetCampaignDetailInput struct {
	ID int `uri:"id" binding:"required"` // menangkap uri parameter dari url yg contoh/1 | 2 | 3 <-- uri
}

type CreateCampaignInput struct {
	Name             string `json:"name" binding:"required"`
	ShortDescription string `json:"short_description" binding:"required"`
	Description      string `json:"description" binding:"required"`
	GoalAmount       int    `json:"goal_amount" binding:"required"`
	Perks            string `json:"perks" binding:"required"`
	User             user.User
}

type CreateCampaignImageInput struct {
	CampaignID int  `form:"campaign_id" binding:"required"` // form apabila formatnya form bukan json
	IsPrimary  bool `form:"is_primary"`                     // form apabila formatnya form bukan json
	User       user.User
}
