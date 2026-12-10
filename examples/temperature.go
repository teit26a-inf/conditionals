package examples

// Diese Datei enthält Beispiele für Verzweigungen, die eine
// Temperatur in Grad Celsius auswerten. Die Bedingungen sind
// dieselben wie bei den Zahlenbeispielen, die geprüften Werte
// haben hier aber eine Bedeutung.

import "fmt"

// FreezingWarning erwartet eine Temperatur in Grad Celsius und gibt
// nur bei Frost, also unterhalb von `0` Grad, eine Warnung aus.
func FreezingWarning(celsius int) {
	if celsius < 0 {
		fmt.Println("warning: freezing")
	}
	// Verzweigung mit nur einem Zweig:
	// - Die Ausgabe erfolgt nur im Ausnahmefall.
	// - Für alle anderen Temperaturen gibt es nichts zu tun,
	//   deshalb wird kein `else` benötigt.
}

// WaterState erwartet eine Temperatur in Grad Celsius und liefert
// den Aggregatzustand von Wasser ("solid", "liquid" oder "gas").
func WaterState(celsius int) string {
	if celsius <= 0 {
		return "solid"
	} else if celsius < 100 {
		return "liquid"
	} else {
		return "gas"
	}
	// Verzweigung mit mehreren Fällen:
	// - Die Grenzen `0` und `100` legen fest, wo ein Fall endet
	//   und der nächste beginnt.
	// - `<=` und `<` entscheiden darüber, zu welchem Fall die Grenze
	//   selbst gehört: `0` Grad zählt hier zu "solid", `100` Grad zu "gas".
	// - Die zweite Bedingung kommt ohne untere Grenze aus, weil sie nur
	//   geprüft wird, wenn die erste nicht zugetroffen hat.
	// - Die Reihenfolge ist deshalb entscheidend: Stünde `celsius < 100`
	//   zuerst, wären auch Minusgrade "liquid".
}

// IsComfortable erwartet eine Temperatur in Grad Celsius und liefert
// `true`, falls sie im angenehmen Bereich von `18` bis `24` Grad liegt.
func IsComfortable(celsius int) bool {
	return celsius >= 18 && celsius <= 24
	// Zusammengesetzte Bedingung für einen Bereich:
	// - Ein Bereich braucht zwei Vergleiche, eine untere und eine obere Grenze.
	// - `&&` verbindet sie: Nur wenn beide zutreffen, ist das Ergebnis `true`.
	// - Eine Schreibweise wie `18 <= celsius <= 24` gibt es in Go nicht.
}
