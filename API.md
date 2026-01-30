

Post http://localhost:20100/acl/user/v1/GetUserByID
in: "Userid":3
outOk: {
		"msg":       "ok",
		"regReturn": regReturn,
	}
outErro: {
			"msg": "error",
			"err": err.Error(),
		}

