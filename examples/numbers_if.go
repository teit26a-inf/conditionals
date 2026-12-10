package examples

// Diese Datei enthält Beispiele für Verzweigungen,
// die eine einzelne Zahl prüfen und davon abhängig
// unterschiedliche Wege gehen.

import "fmt"

// PrintIfPositive erwartet eine Zahl `n` und gibt sie nur dann
// auf der Konsole aus, wenn sie größer als `0` ist.
// Für `n <= 0` passiert nichts.
func PrintIfPositive(n int) {
	if n > 0 {
		fmt.Println(n)
	}
	// Einfache Verzweigung mit nur einem Zweig:
	// - Die Bedingung `n > 0` wird ausgewertet.
	// - Nur wenn sie zutrifft, wird der Block in den geschweiften Klammern ausgeführt.
	// - Trifft sie nicht zu, passiert nichts und das Programm läuft danach weiter.
}

// EvenOrOdd1 erwartet eine Zahl `n` und liefert "even",
// falls sie gerade ist, und sonst "odd".
func EvenOrOdd1(n int) string {
	if n%2 == 0 {
		return "even"
	} else {
		return "odd"
	}
	// Verzweigung mit zwei Zweigen:
	// - Trifft die Bedingung zu, wird der `if`-Block ausgeführt.
	// - Andernfalls wird der `else`-Block ausgeführt.
	// - Genau einer der beiden Zweige wird ausgeführt, niemals beide.
}

// EvenOrOdd2 erwartet eine Zahl `n` und liefert "even",
// falls sie gerade ist, und sonst "odd".
func EvenOrOdd2(n int) string {
	if n%2 == 0 {
		return "even"
	}

	return "odd"
	// Dieselbe Entscheidung ohne `else`:
	// - `return` beendet die Funktion sofort, sobald das Ergebnis feststeht.
	// - Die letzte Zeile wird deshalb nur erreicht, wenn die Bedingung nicht zutrifft.
	// - Das Verhalten ist identisch zu `EvenOrOdd1`; welche Schreibweise
	//   besser lesbar ist, hängt vom Einzelfall ab.
}

// SignLabel1 erwartet eine Zahl `n` und beschreibt ihr Vorzeichen
// mit einem Wort ("negative", "zero" oder "positive").
func SignLabel1(n int) string {
	if n < 0 {
		return "negative"
	} else if n == 0 {
		return "zero"
	} else {
		return "positive"
	}
	// Verzweigung mit mehreren Fällen:
	// - Die Bedingungen werden der Reihe nach geprüft.
	// - Die erste zutreffende Bedingung entscheidet, welcher Zweig ausgeführt wird.
	// - Der `else`-Zweig fängt alle übrigen Fälle ab.
	// - Die Reihenfolge ist wichtig: `n == 0` wird nur geprüft,
	//   wenn `n < 0` bereits nicht zugetroffen hat.
}

// SignLabel2 erwartet eine Zahl `n` und beschreibt ihr Vorzeichen
// mit einem Wort ("negative", "zero" oder "positive").
func SignLabel2(n int) string {
	if n < 0 {
		return "negative"
	}
	if n == 0 {
		return "zero"
	}

	return "positive"
	// Dieselben Fälle als Folge einzelner `if`-Anweisungen:
	// - Jede Prüfung verlässt die Funktion sofort, wenn sie zutrifft.
	// - Eine Zeile wird also nur erreicht, wenn alle Bedingungen davor
	//   nicht zugetroffen haben.
	// - Auch hier bleibt die Reihenfolge der Prüfungen entscheidend.
}

// IsSingleDigit erwartet eine Zahl `n` und liefert `true`,
// falls sie einstellig ist, also zwischen `0` und `9` liegt.
func IsSingleDigit(n int) bool {
	return n >= 0 && n <= 9
	// Zusammengesetzte Bedingung:
	// - `&&` bedeutet "und": Das Ergebnis ist nur `true`,
	//   wenn beide Teilbedingungen zutreffen.
	// - Eine Bedingung ist selbst ein Wert vom Typ `bool`
	//   und kann deshalb direkt zurückgegeben werden.
	// - Eine Verzweigung ist dafür nicht nötig.
}
