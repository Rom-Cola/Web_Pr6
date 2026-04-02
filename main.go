package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

type LoadResults struct {
	HasResults bool
	Busbar     BusbarData
	Shop       ShopData
}

type BusbarData struct {
	SumPn, Kv, Ne, Kp float64
	Pp, Qp, Sp, Ip    float64
}

type ShopData struct {
	SumPn, Kv, Ne, Kp float64
	Pp, Qp, Sp, Ip    float64
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <title>Електронавантаження | ПР6</title>
    <style>
        :root {
            --primary: #4f46e5;
            --bg: #f8fafc;
            --card-bg: #ffffff;
            --text: #1e293b;
            --accent: #6366f1;
        }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: var(--bg); color: var(--text); line-height: 1.6; margin: 0; padding: 20px; }
        .container { max-width: 1000px; margin: 0 auto; }
        .card { background: var(--card-bg); padding: 30px; border-radius: 12px; box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1); margin-bottom: 30px; }
        h1 { text-align: center; color: var(--primary); margin-bottom: 40px; }
        h2 { border-bottom: 2px solid var(--bg); padding-bottom: 10px; color: var(--primary); margin-top: 0; }
        h3 { font-size: 1.1rem; color: #64748b; margin-top: 20px; border-left: 4px solid var(--primary); padding-left: 10px; }
        table { width: 100%; border-collapse: collapse; margin: 15px 0; font-size: 0.9rem; }
        th, td { border: 1px solid #e2e8f0; padding: 10px; text-align: center; }
        th { background-color: #f1f5f9; font-weight: 600; }
        input[type="number"] { width: 70px; padding: 5px; border: 1px solid #cbd5e1; border-radius: 4px; text-align: center; }
        button { background: var(--primary); color: white; border: none; padding: 14px; border-radius: 6px; cursor: pointer; font-weight: bold; transition: background 0.3s; width: 100%; font-size: 1rem; margin-top: 20px; }
        button:hover { background: var(--accent); }
        .result-box { background: #f1f5f9; padding: 25px; border-radius: 8px; border-left: 5px solid var(--primary); margin-top: 20px; }
        .res-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 15px; }
        .val { font-weight: bold; color: var(--primary); }
        .footer-inputs { display: flex; justify-content: flex-end; gap: 20px; margin-top: 15px; font-size: 0.9rem; font-weight: 600; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Розрахунок навантажень методом упорядкованих діаграм</h1>

        <div class="card">
            <form method="POST" action="/calculate">
                <h2>1. Склад електроприймачів ШР1 (ШР2, ШР3)</h2>
                <table>
                    <thead>
                        <tr><th>Найменування ЕП</th><th>К-сть (n)</th><th>P_н (кВт)</th><th>K_в</th><th>tg φ</th></tr>
                    </thead>
                    <tbody>
                        <tr><td>Шліфувальний верстат</td><td><input type="number" name="n1" value="4"></td><td><input type="number" step="any" name="p1" value="20"></td><td><input type="number" step="any" name="k1" value="0.15"></td><td><input type="number" step="any" name="tg1" value="1.33"></td></tr>
                        <tr><td>Свердлильний верстат</td><td><input type="number" name="n2" value="2"></td><td><input type="number" step="any" name="p2" value="14"></td><td><input type="number" step="any" name="k2" value="0.12"></td><td><input type="number" step="any" name="tg2" value="1.0"></td></tr>
                        <tr><td>Фуговальний верстат</td><td><input type="number" name="n3" value="4"></td><td><input type="number" step="any" name="p3" value="42"></td><td><input type="number" step="any" name="k3" value="0.15"></td><td><input type="number" step="any" name="tg3" value="1.33"></td></tr>
                        <tr><td>Циркулярна пила</td><td><input type="number" name="n4" value="1"></td><td><input type="number" step="any" name="p4" value="36"></td><td><input type="number" step="any" name="k4" value="0.3"></td><td><input type="number" step="any" name="tg4" value="1.52"></td></tr>
                        <tr><td>Прес</td><td><input type="number" name="n5" value="1"></td><td><input type="number" step="any" name="p5" value="20"></td><td><input type="number" step="any" name="k5" value="0.5"></td><td><input type="number" step="any" name="tg5" value="0.75"></td></tr>
                        <tr><td>Полірувальний верстат</td><td><input type="number" name="n6" value="1"></td><td><input type="number" step="any" name="p6" value="40"></td><td><input type="number" step="any" name="k6" value="0.22"></td><td><input type="number" step="any" name="tg6" value="1.0"></td></tr>
                        <tr><td>Фрезерний верстат</td><td><input type="number" name="n7" value="2"></td><td><input type="number" step="any" name="p7" value="32"></td><td><input type="number" step="any" name="k7" value="0.2"></td><td><input type="number" step="any" name="tg7" value="1.0"></td></tr>
                        <tr><td>Вентилятор</td><td><input type="number" name="n8" value="1"></td><td><input type="number" step="any" name="p8" value="20"></td><td><input type="number" step="any" name="k8" value="0.65"></td><td><input type="number" step="any" name="tg8" value="0.75"></td></tr>
                    </tbody>
                </table>

                <h2>2. Крупні ЕП (живлення від ТП)</h2>
                <table>
                    <thead>
                        <tr><th>Найменування ЕП</th><th>К-сть (n)</th><th>P_н (кВт)</th><th>K_в</th><th>tg φ</th></tr>
                    </thead>
                    <tbody>
                        <tr><td>Зварювальний трансформатор</td><td><input type="number" name="nb1" value="2"></td><td><input type="number" step="any" name="pb1" value="100"></td><td><input type="number" step="any" name="kb1" value="0.2"></td><td><input type="number" step="any" name="tgb1" value="3.0"></td></tr>
                        <tr><td>Сушильна шафа</td><td><input type="number" name="nb2" value="2"></td><td><input type="number" step="any" name="pb2" value="120"></td><td><input type="number" step="any" name="kb2" value="0.8"></td><td><input type="number" step="any" name="tgb2" value="0.0"></td></tr>
                    </tbody>
                </table>

                <div class="footer-inputs">
                    <span>Kp (ШР): <input type="number" step="0.01" name="kp_shr" value="1.25"></span>
                    <span>Kp (Цех): <input type="number" step="0.01" name="kp_shop" value="0.7"></span>
                </div>

                <button type="submit">Провести розрахунок навантажень</button>
            </form>

            {{if .HasResults}}
            <div class="result-box">
                <h3>Показники для одного шинопроводу (ШР):</h3>
                <div class="res-grid">
                    <span>Номінальна потужність: <span class="val">{{printf "%.1f" .Busbar.SumPn}} кВт</span></span>
                    <span>Коефіцієнт використання: <span class="val">{{printf "%.4f" .Busbar.Kv}}</span></span>
                    <span>Ефективна кількість ЕП: <span class="val">{{printf "%.0f" .Busbar.Ne}}</span></span>
                    <span>Активна потужність (Pp): <span class="val">{{printf "%.2f" .Busbar.Pp}} кВт</span></span>
                    <span>Реактивна потужність (Qp): <span class="val">{{printf "%.2f" .Busbar.Qp}} квар</span></span>
                    <span>Груповий струм (Ip): <span class="val">{{printf "%.2f" .Busbar.Ip}} А</span></span>
                </div>
                <hr>
                <h3>Показники всього цеху (на шинах ТП):</h3>
                <div class="res-grid">
                    <span>Загальна номінальна потужність: <span class="val">{{printf "%.1f" .Shop.SumPn}} кВт</span></span>
                    <span>Коефіцієнт використання цеху: <span class="val">{{printf "%.4f" .Shop.Kv}}</span></span>
                    <span>Ефективна кількість ЕП цеху: <span class="val">{{printf "%.0f" .Shop.Ne}}</span></span>
                    <span>Розрахункова активна потужність: <span class="val">{{printf "%.2f" .Shop.Pp}} кВт</span></span>
                    <span>Розрахункова реактивна потужність: <span class="val">{{printf "%.2f" .Shop.Qp}} квар</span></span>
                    <span>Розрахунковий струм цеху: <span class="val">{{printf "%.2f" .Shop.Ip}} А</span></span>
                </div>
            </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`

func getF(r *http.Request, key string) float64 {
	val, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return val
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		t := template.Must(template.New("main").Parse(htmlTemplate))
		t.Execute(w, LoadResults{})
		return
	}

	r.ParseForm()

	// Розрахунок ШР1
	var sPn, sPK, sPKtg, sPn2 float64
	for i := 1; i <= 8; i++ {
		idx := strconv.Itoa(i)
		n := getF(r, "n"+idx)
		p := getF(r, "p"+idx)
		k := getF(r, "k"+idx)
		tg := getF(r, "tg"+idx)

		sPn += n * p
		sPK += n * p * k
		sPKtg += n * p * k * tg
		sPn2 += n * p * p
	}

	busData := BusbarData{
		SumPn: sPn,
		Kv:    sPK / sPn,
		Ne:    math.Ceil((sPn * sPn) / sPn2),
		Kp:    getF(r, "kp_shr"),
	}
	busData.Pp = busData.Kp * sPK
	busData.Qp = sPKtg // ne > 10
	busData.Sp = math.Sqrt(busData.Pp*busData.Pp + busData.Qp*busData.Qp)
	busData.Ip = busData.Pp / 0.38

	// Розрахунок цеху (3 ШР + крупні ЕП)
	var sPn_b, sPK_b, sPKtg_b, sPn2_b float64
	for i := 1; i <= 2; i++ {
		idx := strconv.Itoa(i)
		n := getF(r, "nb"+idx)
		p := getF(r, "pb"+idx)
		k := getF(r, "kb"+idx)
		tg := getF(r, "tgb"+idx)

		sPn_b += n * p
		sPK_b += n * p * k
		sPKtg_b += n * p * k * tg
		sPn2_b += n * p * p
	}

	tPn := 3*sPn + sPn_b
	tPK := 3*sPK + sPK_b
	tPKtg := 3*sPKtg + sPKtg_b
	tPn2 := 3*sPn2 + sPn2_b

	shopData := ShopData{
		SumPn: tPn,
		Kv:    tPK / tPn,
		Ne:    math.Ceil((tPn * tPn) / tPn2),
		Kp:    getF(r, "kp_shop"),
	}
	shopData.Pp = shopData.Kp * tPK
	shopData.Qp = shopData.Kp * tPKtg
	shopData.Sp = math.Sqrt(shopData.Pp*shopData.Pp + shopData.Qp*shopData.Qp)
	shopData.Ip = shopData.Pp / 0.38

	res := LoadResults{HasResults: true, Busbar: busData, Shop: shopData}
	t := template.Must(template.New("main").Parse(htmlTemplate))
	t.Execute(w, res)
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/calculate", mainHandler)
	fmt.Println("Load Calculator (Ordered Diagrams) running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
