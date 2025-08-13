package main

// createRealDataExample 创建基于真实数据结构的示例数据
// 包含学校名称、学校类型、统招生分数线、统招位次、平均分、调剂线
func createRealDataExample() []School {
	return []School{
		// 格式：{Name, SchoolType, UnifiedScore, UnifiedRank, AverageScore, AdjustmentScore, District, StudentCount}

		// 顶尖学校
		{Name: "成都七中(林荫校区)", SchoolType: "公办", UnifiedScore: 655, UnifiedRank: 468, AverageScore: 655, AdjustmentScore: 654, District: "锦江区", StudentCount: 263},
		{Name: "树德中学(宁夏校区)", SchoolType: "公办", UnifiedScore: 649, UnifiedRank: 892, AverageScore: 649, AdjustmentScore: 648, District: "青羊区", StudentCount: 216},
		{Name: "成都七中(高新校区)", SchoolType: "公办", UnifiedScore: 641, UnifiedRank: 1697, AverageScore: 641, AdjustmentScore: 641, District: "武侯区", StudentCount: 235},
		{Name: "石室中学(文庙校区)", SchoolType: "公办", UnifiedScore: 640, UnifiedRank: 1811, AverageScore: 640, AdjustmentScore: 640, District: "武侯区", StudentCount: 235},

		// 重点学校
		{Name: "树德中学(光华校区)", SchoolType: "民办", UnifiedScore: 638, UnifiedRank: 2085, AverageScore: 638, AdjustmentScore: 638, District: "高新区", StudentCount: 282},
		{Name: "树德中学(外国语校区)", SchoolType: "民办", UnifiedScore: 635, UnifiedRank: 2530, AverageScore: 635.0, AdjustmentScore: 635, District: "高新区", StudentCount: 147},
		{Name: "石室中学(北湖校区)", SchoolType: "公办", UnifiedScore: 634, UnifiedRank: 2697, AverageScore: 634.0, AdjustmentScore: 636, District: "武侯区", StudentCount: 231},
		{Name: "石室天府中学", SchoolType: "公办", UnifiedScore: 632, UnifiedRank: 3017, AverageScore: 634, AdjustmentScore: 631, District: "锦江区", StudentCount: 500},
		{Name: "市教科院附中", SchoolType: "公办", UnifiedScore: 630, UnifiedRank: 3345, AverageScore: 632, AdjustmentScore: 630, District: "青羊区", StudentCount: 650},
		{Name: "川师大附中", SchoolType: "公办", UnifiedScore: 629, UnifiedRank: 3502, AverageScore: 631, AdjustmentScore: 628, District: "锦江区", StudentCount: 236},

		// 优质学校
		{Name: "树德淮州学校", SchoolType: "公办", UnifiedScore: 626, UnifiedRank: 4011, AverageScore: 630, AdjustmentScore: 628, District: "金牛区", StudentCount: 450},
		{Name: "成都二中", SchoolType: "公办", UnifiedScore: 626, UnifiedRank: 4011, AverageScore: 628, AdjustmentScore: 624, District: "武侯区", StudentCount: 80},
		{Name: "七中育才东湖校区", SchoolType: "公办", UnifiedScore: 623, UnifiedRank: 4527, AverageScore: 627, AdjustmentScore: 623, District: "武侯区", StudentCount: 400},
		{Name: "七中万达学校", SchoolType: "公办", UnifiedScore: 623, UnifiedRank: 4527, AverageScore: 626, AdjustmentScore: 621, District: "武侯区", StudentCount: 500},
		{Name: "成都英才学校", SchoolType: "公办", UnifiedScore: 621, UnifiedRank: 4861, AverageScore: 625, AdjustmentScore: 621, District: "武侯区", StudentCount: 450},
		{Name: "石室联合弘文学校", SchoolType: "公办", UnifiedScore: 620, UnifiedRank: 5043, AverageScore: 627, AdjustmentScore: 623, District: "锦江区", StudentCount: 400},
		{Name: "七中八一学校", SchoolType: "公办", UnifiedScore: 618, UnifiedRank: 5743, AverageScore: 620, AdjustmentScore: 615, District: "金牛区", StudentCount: 350},
		{Name: "成都十二中(川大附中)", SchoolType: "公办", UnifiedScore: 616, UnifiedRank: 5743, AverageScore: 620, AdjustmentScore: 615, District: "成华区", StudentCount: 320},
		{Name: "树德实验高中", SchoolType: "公办", UnifiedScore: 613, UnifiedRank: 6276, AverageScore: 626, AdjustmentScore: 613, District: "金牛区", StudentCount: 300},
		{Name: "墨池书院中学", SchoolType: "公办", UnifiedScore: 613, UnifiedRank: 6276, AverageScore: 618, AdjustmentScore: 616, District: "青羊区", StudentCount: 280},
		{Name: "石室锦官中学", SchoolType: "公办", UnifiedScore: 612, UnifiedRank: 6451, AverageScore: 617, AdjustmentScore: 615, District: "成华区", StudentCount: 260},
		{Name: "成都东部新区七中", SchoolType: "公办", UnifiedScore: 612, UnifiedRank: 6451, AverageScore: 617, AdjustmentScore: 618, District: "东部新区", StudentCount: 240},
		{Name: "盐道街中学", SchoolType: "公办", UnifiedScore: 611, UnifiedRank: 6626, AverageScore: 617, AdjustmentScore: 610, District: "锦江区", StudentCount: 201},
		{Name: "北二外成都附中", SchoolType: "公办", UnifiedScore: 610, UnifiedRank: 6771, AverageScore: 614, AdjustmentScore: 609, District: "武侯区", StudentCount: 200},
		{Name: "列五中学", SchoolType: "公办", UnifiedScore: 609, UnifiedRank: 6929, AverageScore: 613, AdjustmentScore: 609, District: "成华区", StudentCount: 180},
		{Name: "成都二十中", SchoolType: "公办", UnifiedScore: 607, UnifiedRank: 7284, AverageScore: 612, AdjustmentScore: 606, District: "青羊区", StudentCount: 160},
		{Name: "成都四十九中", SchoolType: "公办", UnifiedScore: 606, UnifiedRank: 7444, AverageScore: 613, AdjustmentScore: 605, District: "成华区", StudentCount: 140},
		{Name: "盐道街中学(南区)", SchoolType: "公办", UnifiedScore: 606, UnifiedRank: 7444, AverageScore: 608, AdjustmentScore: 606, District: "锦江区", StudentCount: 120},
		{Name: "成都铁中", SchoolType: "公办", UnifiedScore: 603, UnifiedRank: 7925, AverageScore: 607, AdjustmentScore: 605, District: "金牛区", StudentCount: 100},
		{Name: "成都东部新区四中", SchoolType: "公办", UnifiedScore: 603, UnifiedRank: 7925, AverageScore: 607, AdjustmentScore: 601, District: "东部新区", StudentCount: 80},
		{Name: "电子科大实验中学", SchoolType: "公办", UnifiedScore: 602, UnifiedRank: 8110, AverageScore: 606, AdjustmentScore: 601, District: "高新区", StudentCount: 60},
		{Name: "玉林中学(芳草校区)", SchoolType: "公办", UnifiedScore: 599, UnifiedRank: 8601, AverageScore: 605, AdjustmentScore: 599, District: "武侯区", StudentCount: 40},
		{Name: "菁才中学", SchoolType: "公办", UnifiedScore: 598, UnifiedRank: 8746, AverageScore: 605, AdjustmentScore: 592, District: "青羊区", StudentCount: 35},
		{Name: "石室成飞中学", SchoolType: "公办", UnifiedScore: 598, UnifiedRank: 8746, AverageScore: 603, AdjustmentScore: 597, District: "成华区", StudentCount: 30},
		{Name: "青羊教科附属实验校", SchoolType: "公办", UnifiedScore: 595, UnifiedRank: 9202, AverageScore: 601, AdjustmentScore: 595, District: "青羊区", StudentCount: 25},
		{Name: "田家炳中学", SchoolType: "公办", UnifiedScore: 594, UnifiedRank: 9354, AverageScore: 601, AdjustmentScore: 593, District: "锦江区", StudentCount: 237},
		{Name: "七中万达(通锦校区)", SchoolType: "公办", UnifiedScore: 591, UnifiedRank: 9790, AverageScore: 605, AdjustmentScore: 583, District: "武侯区", StudentCount: 15},
		{Name: "双流中学(紫东校区)", SchoolType: "公办", UnifiedScore: 591, UnifiedRank: 9790, AverageScore: 599, AdjustmentScore: 586, District: "双流区", StudentCount: 10},
		{Name: "棠湖中学(双江路校区)", SchoolType: "公办", UnifiedScore: 591, UnifiedRank: 9790, AverageScore: 599, AdjustmentScore: 590, District: "双流区", StudentCount: 8},
		{Name: "树德协进中学", SchoolType: "公办", UnifiedScore: 589, UnifiedRank: 10073, AverageScore: 599, AdjustmentScore: 589, District: "金牛区", StudentCount: 5},
		{Name: "成都十八中", SchoolType: "公办", UnifiedScore: 588, UnifiedRank: 10207, AverageScore: 594, AdjustmentScore: 590, District: "成华区", StudentCount: 3},
		{Name: "华西中学(双建校区)", SchoolType: "公办", UnifiedScore: 586, UnifiedRank: 10511, AverageScore: 596, AdjustmentScore: 594, District: "青羊区", StudentCount: 2},
		{Name: "川大附中新城分校", SchoolType: "公办", UnifiedScore: 585, UnifiedRank: 10643, AverageScore: 600, AdjustmentScore: 585, District: "武侯区", StudentCount: 1},
		{Name: "中和中学", SchoolType: "公办", UnifiedScore: 585, UnifiedRank: 10643, AverageScore: 593, AdjustmentScore: 584, District: "高新区", StudentCount: 1},
	}
}

// 数据说明：
// - Name: 学校名称
// - SchoolType: 学校类型（公办/民办）
// - UnifiedScore: 统招生分数线
// - UnifiedRank: 统招位次（按统招线排序的位次）
// - AverageScore: 平均分
// - AdjustmentScore: 调剂线（通常低于统招线）
// - District: 所在区域
// - StudentCount: 2025年统招生名额（总招生计划减去指标到校生名额）
