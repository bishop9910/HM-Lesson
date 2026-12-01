package biz

import "strings"

// 年级统一枚举（Q31）：初一~初三、高一~高三、其他。
// MySQL 5.7 的 CHECK 不生效，写入与筛选都必须经过这里校验。
const (
	GradeC1    = "c1"
	GradeC2    = "c2"
	GradeC3    = "c3"
	GradeG1    = "g1"
	GradeG2    = "g2"
	GradeG3    = "g3"
	GradeOther = "other"
)

var validGrades = map[string]bool{
	GradeC1: true, GradeC2: true, GradeC3: true,
	GradeG1: true, GradeG2: true, GradeG3: true,
	GradeOther: true,
}

// gradeAliases 把历史自由文本（含常见变体）收敛到枚举；匹配不到的落 other。
var gradeAliases = []struct {
	alias string
	code  string
}{
	{"初一", GradeC1}, {"初二", GradeC2}, {"初三", GradeC3},
	{"七年级", GradeC1}, {"八年级", GradeC2}, {"九年级", GradeC3},
	{"高一", GradeG1}, {"高二", GradeG2}, {"高三", GradeG3},
	{"十年级", GradeG1}, {"十一年级", GradeG2}, {"十二年级", GradeG3},
}

// NormalizeGrade 把老师输入/Excel 里的年级转成枚举；已是枚举的原样返回。
func NormalizeGrade(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if validGrades[s] {
		return s
	}
	for _, a := range gradeAliases {
		if strings.Contains(s, a.alias) {
			return a.code
		}
	}
	return GradeOther
}

// IsValidGradeCode 判断是否已是合法枚举。
func IsValidGradeCode(s string) bool { return validGrades[s] }

// GradeLabel 返回中文展示名，供导出/通知等场景使用。
func GradeLabel(code string) string {
	switch code {
	case GradeC1:
		return "初一"
	case GradeC2:
		return "初二"
	case GradeC3:
		return "初三"
	case GradeG1:
		return "高一"
	case GradeG2:
		return "高二"
	case GradeG3:
		return "高三"
	default:
		return "其他"
	}
}

// 学员课程标签（Q30）：group_code 仍是主分组，标签是补充维度。
const (
	CourseClass     = "class"
	CourseOneOnOne  = "one_on_one"
	CourseRecording = "recording"
)

var validCourses = map[string]bool{CourseClass: true, CourseOneOnOne: true, CourseRecording: true}

// IsValidCourse 校验课程标签。
func IsValidCourse(s string) bool { return validCourses[s] }

// IsValidTaskCourse 任务只承接班课/一对一；录播课是学生自主提交，不走任务（ADR-043）。
func IsValidTaskCourse(s string) bool { return s == CourseClass || s == CourseOneOnOne }

// CourseGroupCode 把课程标签映射到主分组；recording 没有主分组。
func CourseGroupCode(course string) string {
	switch course {
	case CourseClass:
		return "class_active"
	case CourseOneOnOne:
		return "one_on_one"
	default:
		return ""
	}
}
