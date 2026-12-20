package evaluator

import (
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"testing"
)

func TestEvalIntegerExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5", 5},
		{"10", 10},
		{"-5", -5},
		{"-10", -10},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"-50 + 100 + -50", 0},
		{"5 * 2 + 10", 20},
		{"5 + 2 * 10", 25},
		{"20 + 2 * -10", 0},
		{"50 / 2 * 2 + 10", 60},
		{"2 * (5 + 10)", 30},
		{"3 * 3 * 3 + 10", 37},
		{"3 * (3 * 3) + 10", 37},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestFixedIntegerArithmetic(t *testing.T) {
	for _, input := range []string{
		"i8(126) + i8(1) == i8(127)",
		"u8(1) - u8(1) == u8(0)",
		"u8(15) * u8(17) == u8(255)",
		"i8(-7) / i8(3) == i8(-2)",
		"i8(-7) % i8(3) == i8(-1)",
		"-i8(127) == i8(-127)",
	} {
		t.Run(input, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, input), true)
		})
	}
	for _, tt := range []struct{ input, want string }{
		{"i8(127) + i8(1)", "integer overflow for i8"},
		{"u8(0) - u8(1)", "integer overflow for u8"},
		{"u8(16) * u8(16)", "integer overflow for u8"},
		{"-i8(-128)", "integer overflow for i8"},
		{"i8(-128) / i8(-1)", "integer overflow for i8"},
		{"i8(1) / i8(0)", "division by zero"},
		{"i8(1) % i8(0)", "modulo by zero"},
	} {
		t.Run(tt.input, func(t *testing.T) { checkOperatorError(t, tt.input, tt.want) })
	}
}

func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"return 10;", 10},
		{"return 10; 9;", 10},
		{"return 2 * 5; 9;", 10},
		{"9; return 2 * 5; 9;", 10},
		{"if (10 > 1) { return 10; }", 10},
		{
			`
		if (10 > 1) {
		 if (10 > 1) {
		   return 10;
		 }
		
		 return 1;
		}
		`,
			10,
		},
		{"let f = fn(x) { return x; 1 / 0 }; f(10) + 1", 11},
		{"let f = fn(x) { let result = x + 10; return result; return 10 }; f(10)", 20},
		{"let f = fn(x) { if x < 0 { return 0 } else if x > 0 { return x }; 1 }; f(42)", 42},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			testIntegerObject(t, evalOperatorInput(t, tt.input), tt.expected)
		})
	}
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"5 + true;",
			"type mismatch: INTEGER + BOOLEAN",
		},
		{
			"5 + true; 5;",
			"type mismatch: INTEGER + BOOLEAN",
		},
		{
			"-true",
			"unknown operator: -BOOLEAN",
		},
		{
			"true + false;",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"true + false + true + false;",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"5; true + false; 5",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"if (10 > 1) { true + false; }",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			`
if (10 > 1) {
  if (10 > 1) {
    return true + false;
  }

  return 1;
}
`,
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"foobar",
			"identifier not found: foobar",
		},
		{
			`"Hello" - "World"`,
			"unknown operator: STRING - STRING",
		},
		{
			`{"name": "Monkey"}[fn(x) { x }];`,
			"unusable as hash key: FUNCTION",
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("no error object returned. got=%T(%+v)",
				evaluated, evaluated)
			continue
		}

		if errObj.Message != tt.expectedMessage {
			t.Errorf("wrong error message. expected=%q, got=%q",
				tt.expectedMessage, errObj.Message)
		}
	}
}

func testEval(input string) object.Object {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	env := object.NewEnvironment()

	return Eval(program, env)
}

func testIntegerObject(t *testing.T, evaluated interface{}, expected int64) bool {
	result, ok := evaluated.(*object.Integer)
	if !ok {
		t.Errorf("object is not Integer. got=%T (%+v)", evaluated, evaluated)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%d, want=%d", result.Value, expected)
		return false
	}

	return true
}

func TestEvalBooleanExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1 < 2", true},
		{"1 > 2", false},
		{"1 < 1", false},
		{"1 > 1", false},
		{"1 == 1", true},
		{"1 != 1", false},
		{"1 == 2", false},
		{"1 != 2", true},
		{"true == true", true},
		{"false == false", true},
		{"true == false", false},
		{"true != false", true},
		{"false != true", true},
		{"(1 < 2) == true", true},
		{"(1 < 2) == false", false},
		{"(1 > 2) == true", false},
		{"(1 > 2) == false", true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestBangOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"!true", false},
		{"!false", true},
		{"!5", false},
		{"!!true", true},
		{"!!false", false},
		{"!!5", true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestIfElseExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"if (true) { 10 }", nil},
		{"if (false) { 10 }", nil},
		{"if (1) { 10 }", nil},
		{"if (1 < 2) { 10 }", nil},
		{"if (1 > 2) { 10 }", nil},
		{"if (1 > 2) { 10 } else { 20 }", 20},
		{"if (1 < 2) { 10 } else { 20 }", 10},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)
		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testUnitObject(t, evaluated)
		}
	}
}

func TestElseIfEvaluation(t *testing.T) {
	for _, input := range []string{
		"if true { 42 } else if missing { 0 } else { 1 }",
		"if false { 0 } else if true { 42 } else { 1 / 0 }",
		"if false { 0 } else if false { 1 } else { 42 }",
		"if true { fn(x) { x + 2 } } else if false { 0 } else { 1 }(40)",
		`if false { 0 } else if let Ok(n) = i64.parse("010") { n + 32 } else { 1 }`,
		`if false { 0 } else if let Ok(n) = i8.parse("128") { 1 } else { 42 }`,
	} {
		t.Run(input, func(t *testing.T) {
			testIntegerObject(t, evalOperatorInput(t, input), 42)
		})
	}
	checkOperatorError(t, "if false { 0 } else if missing { 1 } else { 2 }", "identifier not found: missing")
}

func testBooleanObject(t *testing.T, obj object.Object, expected bool) bool {
	result, ok := obj.(*object.Boolean)
	if !ok {
		t.Errorf("object is not Boolean. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%t, want=%t",
			result.Value, expected)
		return false
	}
	return true
}

func testUnitObject(t *testing.T, obj object.Object) bool {
	if obj != UNIT {
		t.Errorf("object is not UNIT. got=%T (%+v)", obj, obj)
		return false
	}
	return true
}

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"let a = 5; a;", 5},
		{"let a = 5 * 5; a;", 25},
		{"let a = 5; let b = a; b;", 5},
		{"let a = 5; let b = a; let c = a + b + 5; c;", 15},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestFunctionObject(t *testing.T) {
	input := "fn(x) { x + 2; };"

	evaluated := testEval(input)
	fn, ok := evaluated.(*object.Function)
	if !ok {
		t.Fatalf("object is not Function. got=%T (%+v)", evaluated, evaluated)
	}

	if len(fn.Parameters) != 1 {
		t.Fatalf("function has wrong parameters. Parameters=%+v",
			fn.Parameters)
	}

	if fn.Parameters[0].String() != "x" {
		t.Fatalf("parameter is not 'x'. got=%q", fn.Parameters[0])
	}

	expectedBody := "(x + 2)"

	if fn.Body.String() != expectedBody {
		t.Fatalf("body is not %q. got=%q", expectedBody, fn.Body.String())
	}
}

func TestFunctionApplication(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"let identity = fn(x) { x; }; identity(5);", 5},
		{"let identity = fn(x) { return x; }; identity(5);", 5},
		{"let double = fn(x) { x * 2; }; double(5);", 10},
		{"let add = fn(x, y) { x + y; }; add(5, 5);", 10},
		{"let add = fn(x, y) { x + y; }; add(5 + 5, add(5, 5));", 20},
		{"fn(x) { x; }(5)", 5},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestClosures(t *testing.T) {
	input := `
let newAdder = fn(x){
	fn(y) { x - y };
};

let addTwo=newAdder(1);
addTwo(2);`

	testIntegerObject(t, testEval(input), -1)
}

func TestStringLiteral(t *testing.T) {
	input := `"Hello World!"`

	evaluated := testEval(input)
	str, ok := evaluated.(*object.String)
	if !ok {
		t.Fatalf("object is not String. got=%T (%+v)", evaluated, evaluated)
	}

	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. got=%q", str.Value)
	}
}

func TestStringConcatenation(t *testing.T) {
	input := `"Hello" + " " + "世界!"`

	evaluated := testEval(input)
	str, ok := evaluated.(*object.String)
	if !ok {
		t.Fatalf("object is not String. got=%T (%+v)", evaluated, evaluated)
	}

	if str.Value != "Hello 世界!" {
		t.Errorf("String has wrong value. got=%q", str.Value)
	}
}

func TestBuiltinFunctions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`"".len()`, 0},
		{`"four".len()`, 4},
		{`"hello 世界".len()`, 8},
		{`"lorem ipsum".len()`, 11},                       // filler text
		{`"다람쥐 헌 쳇바퀴에 타고파".len()`, 14},                    // korean pangrams
		{`"Cwm fjord veg balks nth pyx quiz.".len()`, 33}, // perfect pangrams
		{`"Ξεσκεπάζω την ψυχοφθόρα βδελυγμία".len()`, 33},                                                                   // greek pangrams
		{`"עטלף אבק נס דרך מזגן שהתפוצץ כי חם".len()`, 34},                                                                  // hebrew pangrams
		{`"키스의 고유조건은 입술끼리 만나야 하고 특별한 기술은 필요치 않다".len()`, 36},                                                                // korean pangrams
		{`"Ξεσκεπάζω την ψυχοφθόρα βδελυγμία".len()`, 33},                                                                   // greek pangrams
		{`"Nyx' Bö drückt Vamps Quiz-Floß jäh weg".len()`, 38},                                                              // german pangram
		{`"The quick brown fox jumps over the lazy dog".len()`, 43},                                                         // pangram
		{`"Эй, жлоб! Где туз? Прячь юных съёмщиц в шкаф.".len()`, 45},                                                       // russian pangram                                                                                   // spanish pangram
		{`"よむほまれをえ きみへちゆうもく ひんとおそわりふやせ めいろぬけて あらのにたね はなさかすこつしる".len()`, 51},                                                 // japanese pangram
		{`"とりなくこゑす ゆめさませ みよあけわたる ひんかしを そらいろはえて おきつへに ほふねむれゐぬ もやのうち".len()`, 55},                                             // japanese pangram
		{`"Quel vituperabile xenofobo zelante assaggia il whisky ed esclama: alleluja!".len()`, 75},                         // italian pangram
		{`"El pingüino Wenceslao hizo kilómetros bajo exhaustiva lluvia y frío, añoraba a su querido cachorro.".len()`, 99}, // spanish pangram
		{`"သီဟိုဠ်မှ ဉာဏ်ကြီးရှင်သည် အာယုဝဍ္ဎနဆေးညွှန်းစာကို ဇလွန်ဈေးဘေး ဗာဒံပင်ထက် အဓိဋ္ဌာန်လျက် ဂဃနဏဖတ်ခဲ့သည်။".len()`, 101},                    // burmese pangrams
		{`"در صورت حذف این چند واژه غلط به شکیل، ثابت و جامع‌تر ساختن پاراگراف شعر از لحاظ دوری از قافیه‌های اضافه کمک می‌شود".len()`, 114},       //nolint:staticcheck // arabic pangram contains ZWNJ
		{`"Dès Noël, où un zéphyr haï me vêt de glaçons würmiens, je dîne d’exquis rôtis de bœuf au kir, à l’aÿ d’âge mûr, &cætera.".len()`, 120}, // french pangram
		{`"เป็นมนุษย์สุดประเสริฐเลิศคุณค่า กว่าบรรดาฝูงสัตว์เดรัจฉาน จงฝ่าฟันพัฒนาวิชาการ อย่าล้างผลาญฤๅเข่นฆ่าบีฑาใคร ไม่ถือโทษโกรธแช่งซัดฮึดฮัดด่า หัดอภัยเหมือนกีฬาอัชฌาสัย ปฏิบัติประพฤติกฎกำหนดใจ  ูดจาให้จ๊ะ ๆ จ๋า น่าฟังเอยฯ".len()`, 216},                                // thai pangrams
		{`"ঊনিশে কার্তিক রাত্র সাড়ে আট ঘটিকায় ভৈরবনিবাসী ব্যাংকের ক্ষুদ্র ঋণগ্রস্ত অভাবী দুঃস্থ পৌঢ় কৃষক এজাজ মিঞা হাতের কাছে ঔষধ থাকিতেও ঐ ঋণের ডরেই চোখে ঝাপসা দেখিয়া বুকের যন্ত্রণায় ঈষৎ কাঁপিয়া উঠিয়া উঠানে বিছানো ধূসর রঙের ফরাশের উপর ঢলিয়া পড়িলেন।".len()`, 247}, // bengali pangrams
		{`"天地玄黃 宇宙洪荒 日月盈昃 辰宿列張 寒來暑往 秋收冬藏 閏餘成歲 律召調陽 雲騰致雨 露結爲霜 金生麗水 玉出崑岡 劍號巨闕 珠稱夜光 果珍李柰 菜重芥薑 海鹹河淡 鱗潛羽翔 龍師火帝 鳥官人皇 始制文字 乃服衣裳 推位讓國 有虞陶唐 弔民伐罪 周發殷湯 坐朝問道 垂拱平章 愛育黎首 臣伏戎羌 遐邇壹體 率賓歸王 鳴鳳在樹 白駒食場 化被草木 賴及萬方 蓋此身髮 四大五常 恭惟鞠養 豈敢毀傷 女慕貞絜 男效才良 知過必改 得能莫忘 罔談彼短 靡恃己長 信使可覆 器欲難量 墨悲絲淬 詩讃羔羊 景行維賢 克念作聖 德建名立 形端表正 空谷傳聲 虛堂習聽 禍因惡積 福緣善慶 尺璧非寶 寸陰是競 資父事君 曰嚴與敬 孝當竭力 忠則盡命 臨深履薄 夙興溫凊 似蘭斯馨 如松之盛 川流不息 淵澄取映 容止若思 言辭安定 篤初誠美 慎終宜令 榮業所基 籍甚無竟 學優登仕 攝職從政 存以甘棠 去而益詠 樂殊貴賤 禮別尊卑 上咊下睦 夫唱婦隨 外受傅訓 入奉母儀 諸姑伯叔 猶子比兒 孔懷兄弟 同气連枝 交友投分 切磨箴規 仁慈隱惻 造次弗離 節義廉退 顛沛匪虧 性靜情逸 心動神疲 守眞志滿 逐物意移 堅持雅操 好爵自縻 都邑華夏 東西二京 背邙面洛 浮渭據涇 宮殿盤鬱 樓觀飛驚 圖寫禽獸 畫彩仙靈 丙舍傍啟 甲帳對楹 肆筵設席 鼓瑟吹笙 升階納陛 弁轉疑星 右通廣內 左達承明 既集墳典 亦聚羣英 杜稾鍾隸 漆書壁經 府羅將相 路俠槐卿 戶封八縣 家給千兵 高冠陪輦 驅轂振纓 世祿侈富 車駕肥輕 策功茂實 勒碑刻銘 磻溪伊尹 佐時阿衡 奄宅曲阜 微旦孰營 桓公匡合 濟弱扶傾 綺迴漢惠 說感武丁 俊乂密勿 多士寔寧 晉楚更霸 趙魏困橫 假途滅虢 踐土會盟 何遵約法 韓弊煩刑 起翦頗牧 用軍最精 宣威沙漠 馳譽丹青 九州禹跡 百郡秦并 嶽宗恆岱 禪主云亭 雁門紫塞 雞田赤城 昆池碣石 鉅野洞庭 曠遠緜邈 巖岫杳冥 治本於農 務茲稼穡 俶載南畝 我藝黍稷 稅熟貢新 勸賞黜陟 孟軻敦素 史魚秉直 庶幾中庸 勞謙謹敕 聆音察理 鑑皃辧色 貽厥嘉猷 勉其祗植 省躬譏誡 寵增抗極 殆辱近恥 林皋幸即 兩疏見機 解組誰逼 索居閒處 沈默寂寥 求古尋論 散慮逍遙 欣奏累遣 慼謝歡招 渠荷的歷 園莽抽條 枇杷晚翠 梧桐早凋 陳根委翳 落葉飄颻 游鯤獨運 夌摩絳霄 耽讀翫市 寓目囊箱 易輶攸畏 屬耳垣牆 具膳喰飯 適口充腸 飽飫亯宰 飢厭糟糠 親戚故舊 老少異糧 妾御績紡 侍巾帷房 紈扇圓潔 銀燭煒煌 晝瞑夕寐 籃筍象牀 弦歌酒讌 接杯舉觴 矯手頓足 悅豫且康 嫡後嗣續 祭祀烝嘗 稽顙再拜 悚懼恐惶 箋牒簡要 顧答審詳 骸垢想浴 執熱願涼 驢騾犢特 駭躍超驤 誅斬賊盜 捕獲叛亡 布射遼丸 嵇琴阮嘯 恬筆倫紙 鈞巧任釣 釋紛利俗 並皆佳妙 毛施淑姿 工顰妍笑 秊矢每催 曦暉朗耀 琁璣懸斡 晦魄環照 指薪脩祜 永綏吉劭 矩步引領 俯仰廊廟 束帶矜莊 徘徊瞻眺 孤陋寡聞 愚蒙等誚 謂語助者 焉哉乎也".len()`, 1249}, // 千字文
		{`"🐒".len()`, 1},
		{`(1).len()`, "argument to `len` not supported INTEGER"},
		{`"one".len("two")`, "wrong number of arguments. got=2, want=1"},
		{`[1, 2, 3].len()`, 3},
		{`[].len()`, 0},
		{`print("hello", "world!")`, nil},
		{`[1, 2, 3].first()`, expectedIntegerOption{present: true, value: 1}},
		{`[].first()`, expectedIntegerOption{}},
		{`(1).first()`, "argument to `first` must be ARRAY, got INTEGER"},
		{`[1, 2, 3].last()`, expectedIntegerOption{present: true, value: 3}},
		{`[].last()`, expectedIntegerOption{}},
		{`(1).last()`, "argument to `last` must be ARRAY, got INTEGER"},
		{`[1, 2, 3].rest()`, []int{2, 3}},
		{`[].rest()`, []int{}},
		{`[].push(1)`, []int{1}},
		{`(1).push(1)`, "argument to `push` must be ARRAY, got INTEGER"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			checkBuiltinTestResult(t, testEval(tt.input), tt.expected)
		})
	}
}

func checkBuiltinTestResult(t *testing.T, evaluated object.Object, expected any) {
	t.Helper()
	switch want := expected.(type) {
	case int:
		testIntegerObject(t, evaluated, int64(want))
	case nil:
		testUnitObject(t, evaluated)
	case string:
		checkBuiltinError(t, evaluated, want)
	case expectedIntegerOption:
		assertIntegerOption(t, evaluated, want)
	case []int:
		checkBuiltinArray(t, evaluated, want)
	default:
		t.Fatalf("unsupported expected value: %T", expected)
	}
}

func checkBuiltinError(t *testing.T, evaluated object.Object, want string) {
	t.Helper()
	errObj, ok := evaluated.(*object.Error)
	if !ok {
		t.Fatalf("object is not Error. got=%T (%+v)", evaluated, evaluated)
	}
	if errObj.Message != want {
		t.Fatalf("wrong error message. expected=%q, got=%q", want, errObj.Message)
	}
}

func checkBuiltinArray(t *testing.T, evaluated object.Object, want []int) {
	t.Helper()
	array, ok := evaluated.(*object.Array)
	if !ok {
		t.Fatalf("obj not Array. got=%T (%+v)", evaluated, evaluated)
	}
	if len(array.Elements) != len(want) {
		t.Fatalf("wrong num of elements. want=%d, got=%d", len(want), len(array.Elements))
	}
	for i, elem := range want {
		testIntegerObject(t, array.Elements[i], int64(elem))
	}
}

func TestArrayLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"

	evaluated := testEval(input)
	result, ok := evaluated.(*object.Array)
	if !ok {
		t.Fatalf("object is not Array. got=%T (%+v)", evaluated, evaluated)
	}

	if len(result.Elements) != 3 {
		t.Fatalf("array has wrong num of elements. got=%d",
			len(result.Elements))
	}

	testIntegerObject(t, result.Elements[0], 1)
	testIntegerObject(t, result.Elements[1], 4)
	testIntegerObject(t, result.Elements[2], 6)
}

type expectedIntegerOption struct {
	present bool
	value   int64
}

func assertIntegerOption(t *testing.T, result object.Object, want expectedIntegerOption) {
	t.Helper()
	option, ok := result.(*object.Option)
	if !ok {
		t.Fatalf("expected Option, got %T (%+v)", result, result)
	}
	value, present := option.Get()
	if present != want.present {
		t.Fatalf("presence = %v, want %v", present, want.present)
	}
	if present {
		testIntegerObject(t, value, want.value)
	}
}

func assertDirectIntegerLookup(t *testing.T, result object.Object, want expectedIntegerOption) {
	t.Helper()
	if want.present {
		testIntegerObject(t, result, want.value)
		return
	}
	assertIntegerOption(t, result, want)
}

func TestArrayIndexExpressions(t *testing.T) {
	tests := []struct {
		input string
		want  expectedIntegerOption
	}{
		{"[1, 2, 3][0]", expectedIntegerOption{true, 1}},
		{"[1, 2, 3][1]", expectedIntegerOption{true, 2}},
		{"[1, 2, 3][2]", expectedIntegerOption{true, 3}},
		{"let i = 0; [1][i];", expectedIntegerOption{true, 1}},
		{"[1, 2, 3][1 + 1];", expectedIntegerOption{true, 3}},
		{"let myArray = [1, 2, 3]; myArray[2];", expectedIntegerOption{true, 3}},
		{"let myArray = [1, 2, 3]; let i = myArray[0]; myArray[i]", expectedIntegerOption{true, 2}},
		{"[1, 2, 3][3]", expectedIntegerOption{}},
		{"[1, 2, 3][-1]", expectedIntegerOption{true, 3}},
		{"[1, 2, 3][-3]", expectedIntegerOption{true, 1}},
		{"[1, 2, 3][-4]", expectedIntegerOption{}},
		{"[][0]", expectedIntegerOption{}},
		{"[][-1]", expectedIntegerOption{}},
		{"[1][" + minInt64Expression + "]", expectedIntegerOption{}},
		{"[1][" + maxInt64Expression + "]", expectedIntegerOption{}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assertDirectIntegerLookup(t, testEval(tt.input), tt.want)
		})
	}
}

func TestExplicitIndexArithmetic(t *testing.T) {
	input := "let a = [1, 2, 3]; a[0] + a[1] + a[2];"
	testIntegerObject(t, testEval(input), 6)
}

func TestHashMapLiterals(t *testing.T) {
	input := `let two = "two";
	{
		"one": 10 - 9,
		two: 1 + 1,
		"thr" + "ee": 6 / 2,
		4: 4,
		true: 5,
		false: 6
	}`

	evaluated := testEval(input)
	result, ok := evaluated.(*object.HashMap)
	if !ok {
		t.Fatalf("Eval didn't return Hash. got=%T (%+v)", evaluated, evaluated)
	}

	expected := map[object.HashKey]int64{
		(&object.String{Value: "one"}).HashKey():   1,
		(&object.String{Value: "two"}).HashKey():   2,
		(&object.String{Value: "three"}).HashKey(): 3,
		(&object.Integer{Value: 4}).HashKey():      4,
		TRUE.HashKey():                             5,
		FALSE.HashKey():                            6,
	}

	if len(result.Pairs) != len(expected) {
		t.Fatalf("Hash has wrong num of pairs. got=%d", len(result.Pairs))
	}

	for expectedKey, expectedValue := range expected {
		pair, ok := result.Pairs[expectedKey]
		if !ok {
			t.Errorf("no pair for given key in Pairs")
		}

		testIntegerObject(t, pair.Value, expectedValue)
	}
}

func TestHashMapIndexExpressions(t *testing.T) {
	tests := []struct {
		input string
		want  expectedIntegerOption
	}{
		{"{\"foo\": 5}[\"foo\"]", expectedIntegerOption{true, 5}},
		{"{\"foo\": 5}[\"bar\"]", expectedIntegerOption{}},
		{"let key = \"foo\"; {\"foo\": 5}[key]", expectedIntegerOption{true, 5}},
		{"{}[\"foo\"]", expectedIntegerOption{}},
		{"{5: 5}[5]", expectedIntegerOption{true, 5}},
		{"{true: 5}[true]", expectedIntegerOption{true, 5}},
		{"{false: 5}[false]", expectedIntegerOption{true, 5}},
		{"{-1: 7}[-1]", expectedIntegerOption{true, 7}},
		{"{1: 7}[-1]", expectedIntegerOption{}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assertDirectIntegerLookup(t, testEval(tt.input), tt.want)
		})
	}
}

func TestAssignmentExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{
			`let mut x = 5; x = 10; x;`,
			10,
		},
		{
			`let mut x = 5; x = x + 10; x;`,
			15,
		},
		{
			`let mut x = 5; let y = x = 10; y;`,
			10,
		},
		{
			`let mut x = 5; let y = x = 10; x;`,
			10,
		},
		{
			`
			let mut x = 5;
			let y = 10;
			x = y;
			x;
			`,
			10,
		},
		{
			`
			let mut x = 5;
			if (true) {
				x = 10;
			}
			x;
			`,
			10,
		},
		{
			`
			let mut counter = 0;
			let mut i = 0;
			if (i < 5) {
				counter = counter + 1;
				i = i + 1;
			}
			counter;
			`,
			1,
		},
		{
			`let mut a = 0; let mut b = 0; a = b = 5; a;`,
			5,
		},
		{
			`let mut a = 0; let mut b = 0; a = b = 5; b;`,
			5,
		},
		{
			`
			let mut x = 1;
			let f = fn() { let mut x = 99; x; };
			f();
			x;
			`,
			1,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestAssignmentErrors(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"5 = 10;",
			"left side of assignment must be an identifier",
		},
		{
			"let mut x = 5; (x + 1) = 10;",
			"left side of assignment must be an identifier",
		},
		{
			"fn() {} = 5;",
			"left side of assignment must be an identifier",
		},
		{
			"x = 10;",
			"identifier not found: x",
		},
		{
			"let mut x = 1; x = y;",
			"identifier not found: y",
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("no error object returned. got=%T(%+v)", evaluated, evaluated)
			continue
		}

		if errObj.Message != tt.expectedMessage {
			t.Errorf("wrong error message. expected=%q, got=%q",
				tt.expectedMessage, errObj.Message)
		}
	}
}

func TestInfixExpressionNode(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		// 算術演算
		{"5 + 5", 10},
		{"5 - 5", 0},
		{"5 * 5", 25},
		{"10 / 2", 5},
		// 比較演算
		{"5 == 5", true},
		{"5 != 5", false},
		{"5 < 10", true},
		{"5 > 10", false},
		// 代入演算
		{"let mut x = 5; x = 10; x", 10},
		// 複雑な式での代入
		{"let mut x = 5; let y = (x = 3) + 2; y", 5},
		{"let mut x = 5; let y = (x = 3) + 2; x", 3},
		// 文字列の代入
		{`let mut x = "hello"; x = "world"; x`, "world"},
		// booleanの代入
		{"let mut x = true; x = false; x", false},
		// 型が異なる代入（integer -> string）
		{`let mut x = 5; x = "hello"; x`, "hello"},
		// 型が異なる代入（string -> integer）
		{`let mut x = "hello"; x = 10; x`, 10},
		// 型が異なる代入（boolean -> integer）
		{"let mut x = true; x = 42; x", 42},
		// 文字列演算
		{`"Hello" + " " + "World"`, "Hello World"},
		// エラー処理 - 左辺の評価エラー
		{"foobar + 5", "identifier not found: foobar"},
		// エラー処理 - 右辺の評価エラー
		{"5 + foobar", "identifier not found: foobar"},
		// エラー処理 - 型の不一致
		{"5 + true", "type mismatch: INTEGER + BOOLEAN"},
		{"5 + \"hello\"", "type mismatch: INTEGER + STRING"},
	}

	// Note: 未知の演算子（%など）はlexer段階でILLEGALトークンとなるため、
	// evaluatorの"unknown operator"エラーまで到達しない。
	// この種のエラーはparserレベルで検出される。

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		checkInfixTestResult(t, evaluated, tt.expected)
	}
}

func checkInfixTestResult(t *testing.T, evaluated object.Object, expected interface{}) {
	switch expected := expected.(type) {
	case int:
		testIntegerObject(t, evaluated, int64(expected))
	case bool:
		testBooleanObject(t, evaluated, expected)
	case string:
		checkStringOrError(t, evaluated, expected)
	}
}

func checkStringOrError(t *testing.T, evaluated object.Object, expected string) {
	errObj, ok := evaluated.(*object.Error)
	if !ok {
		// エラーではなく文字列値の場合
		strObj, ok := evaluated.(*object.String)
		if !ok {
			t.Errorf("object is not String or Error. got=%T (%+v)", evaluated, evaluated)
			return
		}
		if strObj.Value != expected {
			t.Errorf("string has wrong value. expected=%q, got=%q", expected, strObj.Value)
		}
		return
	}
	// エラーメッセージのチェック
	if errObj.Message != expected {
		t.Errorf("wrong error message. expected=%q, got=%q", expected, errObj.Message)
	}
}

func TestLogicalOperators(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// 基本的な論理演算
		{"true && true", true},
		{"true && false", false},
		{"false && true", false},
		{"false && false", false},
		{"true || true", true},
		{"true || false", true},
		{"false || true", true},
		{"false || false", false},

		// 比較演算子との組み合わせ
		{"5 > 3 && 10 < 20", true},
		{"5 < 3 && 10 < 20", false},
		{"5 > 3 || 10 > 20", true},
		{"5 < 3 || 10 > 20", false},

		// 複数の論理演算子
		{"true && true && true", true},
		{"true && true && false", false},
		{"false || false || true", true},
		{"false || false || false", false},

		// 複合的な式
		{"(5 > 3) && (10 < 20) && (7 == 7)", true},
		{"(5 > 3) && (10 > 20) || (7 == 7)", true},
		{"(5 < 3) || (10 > 20) || (7 != 7)", false},

		// 優先順位のテスト（&&は||より優先順位が高い）
		{"true || false && false", true}, // true || (false && false) = true
		{"false && false || true", true}, // (false && false) || true = true
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestLogicalOperatorShortCircuit(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// 短絡評価のテスト：エラーが発生しないことを確認
		// falseの場合、右辺は評価されない
		{`false && (10 / 0)`, false},

		// trueの場合、右辺は評価されない
		{`true || (10 / 0)`, true},

		// 短絡評価が行われない場合
		// 論理演算子は最後に評価された式の真偽値を返す
		{`true && 5`, true},   // 5 は truthy なので true
		{`false || 10`, true}, // 10 は truthy なので true
		{`true && (5 > 3)`, true},
		{`false || (5 > 3)`, true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestLogicalOperatorErrorPropagation(t *testing.T) {
	tests := []struct {
		input     string
		wantBool  bool
		wantError string
	}{
		{"false && missing_var", false, ""},
		{"true || missing_var", true, ""},
		{"true && missing_var", false, "identifier not found: missing_var"},
		{"false || missing_var", false, "identifier not found: missing_var"},
		{"missing_var && false", false, "identifier not found: missing_var"},
		{"missing_var || true", false, "identifier not found: missing_var"},
		{"true && (1 + true)", false, "type mismatch: INTEGER + BOOLEAN"},
		{"false || (1 + true)", false, "type mismatch: INTEGER + BOOLEAN"},
		{"false && (1 + true)", false, ""},
		{"true || (1 + true)", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := testEval(tt.input)
			if tt.wantError != "" {
				err, ok := got.(*object.Error)
				if !ok {
					t.Fatalf("expected error %q; got %T (%+v)", tt.wantError, got, got)
				}
				if err.Message != tt.wantError {
					t.Fatalf("expected error %q; got %q", tt.wantError, err.Message)
				}
				return
			}
			testBooleanObject(t, got, tt.wantBool)
		})
	}
}

func TestLogicalOperatorShortCircuitAssignments(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"let mut x = 0; false && (x = 1); x;", 0},
		{"let mut x = 0; true || (x = 1); x;", 0},
		{"let mut x = 0; true && (x = 1); x;", 1},
		{"let mut x = 0; false || (x = 1); x;", 1},
		{"let mut x = 0; false || true && (x = 2); x;", 2},
		{"let mut x = 0; true || false && (x = 2); x;", 0},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			testIntegerObject(t, testEval(tt.input), tt.want)
		})
	}
}

func TestLogicalOperatorAssignmentPrecedence(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"let mut x = false; x = false || true; x;", true},
		{"let mut x = true; x = true && false; x;", false},
		{"let mut x = false; let mut y = false; x = y = true; x && y;", true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			testBooleanObject(t, testEval(tt.input), tt.want)
		})
	}
}

func TestRangeBuiltin(t *testing.T) {
	tests := []struct {
		input string
		start int64
		stop  int64
		step  int64
	}{
		{"range(5)", 0, 5, 1},
		{"range(2, 10)", 2, 10, 1},
		{"range(10, 2, -2)", 10, 2, -2},
		{"range(1, 10, 3)", 1, 10, 3},
		{"range(-3, 2)", -3, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := testEval(tt.input)
			rng, ok := got.(*object.Range)
			if !ok {
				t.Fatalf("expected Range, got %T (%+v)", got, got)
			}
			want := object.Range{Start: tt.start, Stop: tt.stop, Step: tt.step}
			if *rng != want {
				t.Fatalf("range got %+v, want %+v", rng, want)
			}
		})
	}
}

func TestRangeBuiltinErrors(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"range()", "wrong number of arguments to `range`. got=0, want=1..3"},
		{"range(1, 2, 3, 4)", "wrong number of arguments to `range`. got=4, want=1..3"},
		{"range(true)", "argument 1 to `range` must be INTEGER, got BOOLEAN"},
		{"range(1, false)", "argument 2 to `range` must be INTEGER, got BOOLEAN"},
		{"range(1, 10, 0)", "range step cannot be zero"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := testEval(tt.input)
			err, ok := got.(*object.Error)
			if !ok || err.Message != tt.want {
				t.Fatalf("expected error %q, got %T (%+v)", tt.want, got, got)
			}
		})
	}
}
