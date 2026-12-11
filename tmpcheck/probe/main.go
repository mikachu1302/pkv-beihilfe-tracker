package main
import ("fmt";"os";"github.com/mikachu1302/pkv-beihilfe-tracker/internal/export")
func main() {
	d := export.NachweisDaten{BeihilfeName:"Quartier", BeihilfeVorname:"Jan", Personalnummer:"4711",
		PflegeName:"Quartier", PflegeVorname:"Marta", Ersatz: export.NachweisPerson{Name:"Kirstin Quartier", Anschrift:"Spitalstr. 94, 79539 Lörrach", Geburt:"01.02.1985"},
		Stundenweise: []export.NachweisZeile{{Datum:"02.02.2026", Stunden:"4"}},
		HonorarStunden:"40,00", Datum:"01.03.2026"}
	n, err := export.Nachweis341a(d, os.Args[1], "probe")
	fmt.Println(n, err)
}
