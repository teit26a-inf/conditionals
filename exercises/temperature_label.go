package exercises

// TemperatureLabel erwartet eine Temperatur in Grad Celsius und
// liefert einen String, der die Temperatur als Wort beschreibt.
func TemperatureLabel(celsius int) string {
	// Hinweis:
	// Prüfen Sie mittels `if`-Anweisungen nacheinander, ob die gegebene
	// Temperatur kleiner als 0 ist, dann kleiner als 20.
	// - Falls sie kleiner als 0 ist, nutzen Sie `return`,
	//   um die Funktion mit dem Rückgabewert "freezing" zu beenden.
	// - Falls sie kleiner als 20 ist, liefern Sie "cold".
	// - Falls keine der Bedingungen zutrifft, liefern Sie "warm".

	if celsius < 0 {
		return "freezing"
	}
	if celsius < 20 {
		return "cold"
	}
	return "warm"
}
