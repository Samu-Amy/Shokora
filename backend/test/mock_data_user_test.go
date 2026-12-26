package main

import (
	"github.com/Samu-Amy/Shokora/internal/data/requests"
	"github.com/Samu-Amy/Shokora/internal/store/user"
)

// ----- DATA -----

// - Users -

var validUsers = []User{
	{
		FirstName:     "Mario",
		LastName:      "Villa",
		Email:         "mario.villa@gmail.com",
		PlainPassword: "hyaA69$hsdlK32-s",
		Birthday:      "05-06",
		Role:          user.RoleCustomer,
		IsVerified:    true,
		HasTwoAuth:    false,
	},
	{
		FirstName:     "Nicola",
		LastName:      "Rossi",
		Email:         "nicolarossi@hotmail.com",
		PlainPassword: "jhsa897&%$acJe",
		IsVerified:    false,
		HasTwoAuth:    false,
	},
	// TODO: continua
}

// - First Name -

var validFirstNames = []string{
	"Mario", "Giulia", "Luca", "Sara", "Alessandro", " Francesca ", "Matteo", "Chiara", "Andrea", "Martina", " Federico", "Elena", "Davide ",
	"Valentina", "Simone ", "Laura", "Nicola", "Giovanna", "Gabriele", "Alice", "Stefano", "Ilaria", " Tommaso ", "Beatrice", "Riccardo",
	"Francesco", "Vanessa", "Alessia", "Emanuele", "Giada", " Antonio", " Sofia ", "Daniele", "Claudia", "Paolo", "Camilla ", "Enrico",
	"Michela", " Vincenzo", "Elisa", "Roberto", "Federica", "Salvatore", "Aurora", "Giorgio", "Veronica", "Fabio", "Chiara", "Simona", " Lorenzo ",
	" Jean-Luc ", "Anna Maria", "D'Angelo", " Élise", "Óscar", "Alessio-Paolo ", "Maria Chiara", "Léa", "José", "Zoë",
}

var notValidFirstNames = []string{
	"",        // vuoto
	"Lu!ca",   // simbolo non consentito
	"An@na",   // simbolo
	"John123", // numeri
	"Élise!",  // simbolo
}

var notValidFirstNamesValidation = map[string]string{
	"":        "required",
	"Lu!ca":   "valid-name",
	"An@na":   "valid-name",
	"John123": "valid-name",
	"Élise!":  "valid-name",
	"sahgdsdasjkhdajsdmnbcjdhfiadkjSHIUYDSAKJDHASjahsdaIUhsdJAKHdi":   "max",
	"sahgdsdasjk&dajsdmnbcjdhfiadkjSHIUYDS%KJDHASjahsd#IUhsd$JAK%Hdi": "max",
	"John😂": "valid-name",
	"🙌Dav":  "valid-name",
	"Gk😎sa": "valid-name",
	"5l😣s@": "valid-name",
}

// - Last Name -

var validLastNames = []string{
	"Rossi", "Bianchi", "Verdi", "Ferrari", " Moretti ", "Galli", "Rinaldi", "Romano", " Conti ", "Costa", "Fontana", "Marini", "Ricci", " De Luca", "Longo", "Martini", "Barbieri",
	"Grassi", " Giordano ", "", "Cattaneo", "Villa", "Serra", "Pellegrini", "Lombardi", "Villa ", "", "Sanna", " Bruno", "Esposito", "Caputo", "Santoro", "D'Amico", "Vitale",
	"Gatti", "Sala", "Piras", "Bertoli", " Amato", " Testa", "", "Corsi", "Pagani", "De Santis", "Fabbri", "Monti", " Bernardi ", "Ruggiero", "Negri", "Ferretti ", "Barone", "",
	"De Luca", "D'Amico", "Di Stefano ", "Van Der Berg", "Leone-Smith", "Del Rio ", "Mc Donald", "O'Connor", "De la Cruz", "San Martín ",
}

var notValidLastNames = []string{
	"Verdi123",  // numeri
	"De@Luca",   // simbolo
	"O'Ne!ll",   // simbolo
	"Mc_Donald", // underscore non permesso
}

var notValidLastNamesValidation = map[string]string{
	"Verdi123":  "valid-name", // numeri
	"De@Luca":   "valid-name", // simbolo
	"O'Ne!ll":   "valid-name", // simbolo
	"Mc_Donald": "valid-name", // underscore non permesso
	"AjhsdjasySFdasDASKsLJMNCkANLMANdakljdaskldnASDhgsdaAHG":      "max",
	"&Ajhsdjasy%SFdasDASKsLJMNCk@ANLMANdakljd$ask#ldnASDhgsdaAHG": "max",
	"John😂": "valid-name",
	"🙌Dav":  "valid-name",
	"Gk😎sa": "valid-name",
	"5l😣s@": "valid-name",
}

// - Birthday -

var validBirthdays = []string{
	"01-01", "14-01", "28-01",
	"03-02", "11-02", "22-02",
	"", "", "", "", "", "", "",
	"29-02", "05-03", "17-03",
	"30-03", "02-04", "09-04",
	"21-04", "27-04", "01-05",
	"13-05", "25-05", "04-06",
	"16-06", "29-06", "07-07",
	"18-07", "31-07", "03-08",
	"", "", "", "", "", "", "",
	"12-08", "24-08", "06-09",
	"15-09", "28-09", "01-10",
	"10-10", "23-10", "31-10",
	"02-11", "14-11", "26-11",
	"05-12", "11-12", "19-12",
	"31-12", "08-01", "19-02",
	"27-03", "08-04", "20-05",
	"09-06", "21-07", "30-08",
	"17-09", "", "31-01",
	"30-04", "28-02", "31-03",
	"30-11", "29-02", "",
}

var notValidBirthdays = []string{
	"32-01",      // giorno invalido
	"00-12",      // giorno invalido
	"15-13",      // mese invalido
	"31-04",      // aprile ha 30 giorni
	"abc-def",    // lettere
	"12/12",      // formato errato
	"12-12-2020", // troppi segmenti
	"05-1😒",      // emojii
}

// - Email -

var validEmails = []string{
	"mario.rossi@example.com", "giulia.bianchi@gmail.com", "luca.verdi@example.com", "sara.ferrari@example.com", "alessandro.moretti@example.com", "francesca.galli@example.com",
	"matteo.rinaldi@gmail.com", "chiara.romano@example.com", "andrea.conti@example.com", "martina.costa@example.com", "federico.fontana@gmail.com", "elena.marini@gmail.com",
	"davide.ricci@example.com", "valentina.deluca@gmail.com", "simone.longo@hotmail.com", "laura.martini@example.com", "nicola.barbieri@example.com", "giovanna.grassi@example.com",
	"gabriele.giordano@example.com", "alice.cattaneo@gmail.com", "stefano.villa@example.com", "ilaria.serra@gmail.com", "tommaso.pellegrini@example.com",
	"beatrice.lombardi@example.com", "riccardo.villa@example.com", "francesco.parisi@gmail.com", "vanessa.sanna@example.com", "alessia.bruno@gmail.com",
	"emanuele.esposito@gmail.com", "giada.caputo@example.com", "antonio.santoro@gmail.com", "sofia.damico@hotmail.com", "daniele.vitale@example.com", "claudia.gatti@example.com",
	"paolo.sala@example.com", "camilla.piras@example.com", "enrico.bertoli@example.com", "michela.amato@hotmail.com", "vincenzo.testa@example.com", "elisa.corsi@example.com",
	"roberto.pagani@example.com", "federica.desantis@example.com", "salvatore.fabbri@example.com", "aurora.monti@example.com", "giorgio.bernardi@example.com",
	"veronica.ruggiero@example.com", "fabio.negri@hotmail.com", "chiara.ferretti@hotmail.com", "simona.barone@example.com", "lorenzo.bellini@gmail.com",
	"user+tag@example.com", "user.name+alias@sub.domain.com", "firstname-lastname@gmail.co.uk", "x@example.com", "user123@sub.mail.example.org", "test_email@example.io",
	"name.surname@company.travel", "a.b.c.d@gmail.com", "_______@example.com",
}

var notValidEmails = []string{
	"",
	"email@123.123.123.123", // formato non valido
	"plainaddress",          // manca @
	"@no-local-part.com",    // manca parte locale
	"username@",             // manca dominio
	"user@.com",             // dominio invalido
	"user@com",              // dominio invalido
	"user@@example.com",     // doppia @
	"user name@example.com", // spazio
	"user#mail.com",         // simbolo non permesso
	"use76sad87sa8dhjsahdsA87adsajhkldas90483kjlaskdh1hj2gasjhnjhdas78das76d8a7sdasjhdghasdnberhjsGDASJDASdjsAhdjasGHDsahgd76asJKdhakdklsajd872aslr@maasjhsaudsadjshaJHYDASJKYDASHJtdasyu786a65dasGDASHJidysjfsd54fdsjhfisdfsdfahdil.comdasjkhASDdjashhjsa78657786saHDjahjhdasjkdsuiaydasdsaddsjakhds",
	"user👌@mail.com", // emoji
}

var notValidEmailsValidation = map[string]string{
	"":                      "required",
	"email@123.123.123.123": "email",
	"plainaddress":          "email",
	"@no-local-part.com":    "email",
	"username@":             "email",
	"user@.com":             "email",
	"user@com":              "email",
	"user@@example.com":     "email",
	"user name@example.com": "email",
	"user#mail.com":         "email",
	"use76sad87sa8dhjsahdsA87adsajhkldas90483kjlaskdh1hj2gasjhnjhdas78das76d8a7sdasjhdghasdnberhjsGDASJDASdjsAhdjasGHDsahgd76asJKdhakdklsajd872aslr@maasjhsaudsadjshaJHYDASJKYDASHJtdasyu786a65dasGDASHJidysjfsd54fdsjhfisdfsdfahdil.comdasjkhASDdjashhjsa78657786saHDjahjhdasjkdsuiaydasdsaddsjakhds": "max",
	"user👌@mail.com": "email",
}

// - Password -

var validPasswords = []string{
	"Password123!",                                  // lettere maiuscole, minuscole, numeri, simbolo
	"jus tletter sabcd",                             // solo lettere minuscole
	"UPPERCASELE TTERS12",                           // maiuscole + numeri
	"mixedCASEpassword",                             // maiuscole e minuscole
	"complex!Pass#01",                               // lettere + numeri + simboli
	"shortB utGood12!",                              // vicino a 12 caratteri
	"LongPasswordExample1234567890!",                // lunga, sicura
	"onlylowercaseletters",                          // solo lettere minuscole
	"MiXeD12 456g",                                  // mix lettere/numeri
	"Symbols!@#Only12",                              // solo simboli + numeri + lettere
	"JustLettersLONGname",                           // lettere lunghe
	"1234abcd5678efgh",                              // lettere e numeri
	"Mix3dC ASE!@#",                                 // lettere, numeri e simboli
	"abcdefgHIJKLMN",                                // lettere maiuscole e minuscole
	"abcdefgh12345678",                              // minuscole + numeri
	"ONLYUPPERCASELETTERS",                          // solo maiuscole
	"!@#ComplexSymbol12",                            // simboli + lettere + numeri
	"lowerUPPER123",                                 // mix semplice
	"SomeRandomPass2024",                            // lettere e numeri
	"SymbolsAndLet ters!@#",                         // mix
	"PasswordWithLONGText1234567890",                // lunga
	"abcDEF123!@#",                                  // mix corto
	"justlowercaseletters2",                         // minuscole + numero
	"UPPERa ndlower123",                             // mix maiuscole/minuscole/numeri
	"Special$$Symbols123",                           // simboli + numeri + lettere
	"SimplepassWord12",                              // semplice
	"AnotherGoodPass!@",                             // simboli + lettere
	"lowercasewithnumber1",                          // minuscole + numero
	"UPPERCASEWI THSYMBOLS!@",                       // maiuscole + simboli
	"RandomLongPasswordExample123!",                 // lunga e sicura
	"MiXeDletters123!",                              // mix corto
	"PasswordMinimal12",                             // vicino a 12 caratteri
	"ComplexLONGPasswordWith123Symbols!@#",          // lunga, sicura
	"JustLe ttersWithUppercase",                     // lettere + maiuscole
	"lowercaseandUPPER12",                           // mix semplice
	"MixedWith123Symbols!@",                         // mix medio
	"LowerUPPERS ymbols123",                         // mix
	"AnotherPass123456",                             // lettere + numeri
	"ShortSym!@#12",                                 // vicino a 12 caratteri
	"LongPasswordWithLettersNumbersAndSymbols-123!", // molto lunga
	"lettersnumbers123",                             // semplice
	"UPPERlower123!",                                // corto, mix
	"Symbols 123!@#",                                // simboli + numeri
	"RandomPassWith12345",                           // lettere + numeri
	"JustLetters12345",                              // lettere + numeri
	"LowerCaseOnlyabcd",                             // minuscole
	"UpperCASEOnlyABCD",                             // maiuscole
	"MixedLettersW ith!@#",                          // mix simboli + lettere
	"SafePassword2026!",                             // semplice ma sicura
	"VeryLo ngPasswordWithLetters123!@#",            // lunga e sicura
	"PassWith Space12!",                             // spazio interno (IMPORTANTE)
	"ValidPasswordWith~Tilde123",
	"Back\\Slash123!!",  // TODO: dovrebbe non essere valida (?)
	"Quotes\"Test123!!", // TODO: dovrebbe non essere valida (?)
	"Brackets[]{}123!!",
	"Pipe|Symbol123!!",
	"MixOfAll!@#123ABCdef",
}

var notValidPasswords = []string{
	"",
	"short",            // meno di 12 caratteri
	"passwordpassword", // comune
	"admin12345678",    // comune
	"aaaaaaaaaaaa",     // ripetizione unico carattere
	"Invalid©Char12",   // simbolo non consentito (©)
	"TooLongPasswordBecauseItExceedsSeventyTwoCharactersWhichIsTheBcryptLimit123!", // troppo lunga
	"  LeadingSpace12", // spazio iniziale non consentito
	"TrailingSpace12 ", // spazio finale non consentito
	" jhd87s#7a6d8% ",  // spazio iniziale e finale
}

var notValidPasswordsValidation = map[string]string{
	"":                 "required",
	"short":            "min",                // meno di 12 caratteri
	"passwordpassword": "no-common-password", // comune
	"admin12345678":    "no-common-password", // comune
	"aaaaaaaaaaaa":     "no-common-password", // ripetizione unico carattere
	"Invalid©Char12":   "valid-password",     // simbolo non consentito (©)
	"TooLongPasswordBecauseItExceedsSeventyTwoCharactersWhichIsTheBcryptLimit123!": "max", // troppo lunga
	"  LeadingSpace12": "no-edge-spaces", // spazio iniziale non consentito
	"TrailingSpace12 ": "no-edge-spaces", // spazio finale non consentito
	" jhd87s#7a6d8% ":  "no-edge-spaces", // spazio iniziale e finale
	"admin✌️12345678":  "valid-password",
}

var userRoles = []user.Role{
	user.RoleCustomer,
	user.RoleCustomer,
	user.RoleAdmin,
	user.RoleCustomer,
	user.RoleEmployee,
	user.RoleEmployee,
	user.RoleCustomer,
	user.RoleAdmin,
	user.RoleAdmin,
	user.RoleDev,
	user.RoleCustomer,
	user.RoleCustomer,
	user.RoleEmployee,
	user.RoleEmployee,
	user.RoleCustomer,
	user.RoleAdmin,
	user.RoleCustomer,
	user.RoleCustomer,
	user.RoleCustomer,
	user.RoleCustomer,
	user.RoleAdmin,
	user.RoleEmployee,
	user.RoleEmployee,
	user.RoleCustomer,
	user.RoleEmployee,
	user.RoleAdmin,
	user.RoleCustomer,
	user.RoleAdmin,
	user.RoleEmployee,
	user.RoleEmployee,
	user.RoleCustomer,
	user.RoleEmployee,
}

var userVerified = []bool{
	false,
	false,
	false,
	true,
	false,
	false,
	false,
	false,
	false,
	true,
	true,
	true,
	true,
	true,
	true,
	true,
	false,
	false,
	true,
	true,
	false,
	false,
	false,
	false,
	false,
	false,
	false,
	true,
	true,
	false,
	false,
	false,
}

var userTwoFactorAuth = []bool{
	false,
	false,
	false,
	true,
	false,
	false,
	false,
	false,
	false,
	true,
	true,
	false,
	true,
	true,
	false,
	true,
	false,
	false,
	true,
	true,
	false,
	false,
	false,
	false,
	false,
	false,
	true,
	false,
	false,
	false,
	false,
}

// ----- FUNCTIONS -----

func makeRegisterUserReq(firstName, lastName, birthday, email, password, passwordConfirmation string) requests.RegisterUserReq {
	return requests.RegisterUserReq{
		UserDataReq: requests.UserDataReq{
			FirstName: firstName,
			LastName:  lastName,
			Birthday:  birthday,
		},
		EmailFieldReq: requests.EmailFieldReq{
			Email: email,
		},
		DoublePasswordFieldReq: requests.DoublePasswordFieldReq{
			Password:             password,
			PasswordConfirmation: passwordConfirmation,
		},
	}
}

func makeLoginUserReq(email, password string) requests.LoginUserReq {
	return requests.LoginUserReq{
		EmailFieldReq: requests.EmailFieldReq{
			Email: email,
		},
		PasswordFieldReq: requests.PasswordFieldReq{
			Password: password,
		},
	}
}
