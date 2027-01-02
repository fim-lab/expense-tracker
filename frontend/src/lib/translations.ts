/**
 * Every label of the UI in English and German, side by side. Read them through
 * t() from $lib/i18n.svelte.ts: `t().nav.dashboard`.
 *
 * tr(en, de) takes both variants of one label; TypeScript makes the German one
 * match the English (a string, or a function with the same parameters for
 * labels with values in them).
 */

class Tr<T> {
	constructor(
		readonly en: T,
		readonly de: T
	) {}
}

const tr = <T>(en: T, de: NoInfer<T>) => new Tr(en, de);

const plural = (n: number, one: string, other: string) => (n === 1 ? one : other);

const tree = {
	common: {
		options: tr('Options', 'Auswahl'),
		showOptions: tr('Show options', 'Auswahl anzeigen'),
		noMatches: tr('No matches', 'Keine Treffer'),
		save: tr('Save', 'Speichern'),
		cancel: tr('Cancel', 'Abbrechen'),
		close: tr('Close', 'Schließen'),
		delete: tr('Delete', 'Löschen'),
		edit: tr('Edit', 'Bearbeiten'),
		add: tr('Add', 'Hinzufügen'),
		create: tr('Create', 'Anlegen'),
		name: tr('Name', 'Name'),
		amount: tr('Amount', 'Betrag'),
		date: tr('Date', 'Datum'),
		description: tr('Description', 'Beschreibung'),
		/** For the heads of narrow table columns. */
		descriptionShort: tr('Description', 'Zweck'),
		account: tr('Account', 'Konto'),
		actions: tr('Actions', 'Aktionen'),
		due: tr('Due', 'Fällig'),
		dueToday: tr('Due today', 'Heute fällig'),
		skip: tr('Skip', 'Skip'),
		nextMonth: tr('Next month', 'Folgemonat'),
		perMonth: tr('Per month', 'Pro Monat'),
		overdueIncluded: tr('overdue included', 'inkl. überfälliger'),
		onAverage: tr('on average', 'im Durchschnitt'),
		nextDue: tr(
			(date: string) => `Next due ${date}.`,
			(date) => `Nächste Fälligkeit: ${date}.`
		),
		nameMissing: tr('Please enter a name.', 'Bitte gib einen Namen ein.'),
		selectAccount: tr('Select account', 'Konto auswählen'),
		selectBudget: tr('Select budget', 'Budget auswählen'),
		selectMonth: tr('Select month', 'Monat auswählen'),
		amountEur: tr('Amount (EUR)', 'Betrag (EUR)'),
		optional: tr('(optional)', '(optional)'),
		amountPositive: tr(
			'Amount must be greater than zero.',
			'Der Betrag muss größer als null sein.'
		),
		selectAccountError: tr('Please select an account.', 'Bitte wähle ein Konto aus.'),
		selectBudgetAndAccount: tr(
			'Please select a budget and an account.',
			'Bitte wähle ein Budget und ein Konto aus.'
		),
		dueDay: tr('Due day', 'Fälligkeitstag'),
		dueDayInvalid: tr(
			'Due day must be a whole number between 1 and 31.',
			'Der Fälligkeitstag muss eine ganze Zahl zwischen 1 und 31 sein.'
		),
		dueDate: tr('Due date', 'Fällig am'),
		frequency: tr('Frequency', 'Rhythmus'),
		dueIn: tr('Due in', 'Fällig in'),
		dueMonth: tr('Due month', 'Fälligkeitsmonat'),
		editItem: tr(
			(name: string) => `Edit ${name}`,
			(name) => `${name} bearbeiten`
		),
		deleteItem: tr(
			(name: string) => `Delete ${name}`,
			(name) => `${name} löschen`
		),
		budget: tr('Budget', 'Budget'),
		tags: tr('Tags', 'Tags'),
		total: tr('Total', 'Gesamt'),
		none: tr('None', 'Keins'),
		loading: tr('Loading…', 'Wird geladen …'),
		panelLinks: tr(
			(title: string) => `${title} links`,
			(title) => `Links zu ${title}`
		)
	},

	nav: {
		dashboard: tr('Dashboard', 'Übersicht'),
		transactions: tr('Transactions', 'Buchungen'),
		accounts: tr('Accounts', 'Konten'),
		budgets: tr('Budgets', 'Budgets'),
		income: tr('Income', 'Einnahmen'),
		bills: tr('Bills', 'Fixkosten'),
		transfer: tr('Transfer', 'Umbuchung'),
		debts: tr('Debts', 'Schulden'),
		pensions: tr('Pensions', 'Altersvorsorge'),
		assets: tr('Assets', 'Sachwerte'),
		goals: tr('Savings goals', 'Sparziele'),
		scenarios: tr('Scenarios', 'Szenarien'),
		tags: tr('Tags', 'Tags'),
		settings: tr('Settings', 'Einstellungen'),
		lightMode: tr('Switch to light mode', 'Zum hellen Design wechseln'),
		darkMode: tr('Switch to dark mode', 'Zum dunklen Design wechseln'),
		logout: tr('Logout', 'Abmelden'),
		openMenu: tr('Open menu', 'Menü öffnen'),
		closeMenu: tr('Close menu', 'Menü schließen')
	},

	login: {
		title: tr('Login', 'Anmeldung'),
		username: tr('Username', 'Benutzername'),
		password: tr('Password', 'Passwort'),
		passwordPlaceholder: tr('password', 'Passwort'),
		submit: tr('Log in', 'Anmelden'),
		invalidCredentials: tr('Invalid credentials', 'Benutzername oder Passwort falsch'),
		connectionFailed: tr('Connection failed', 'Verbindung fehlgeschlagen')
	},

	settings: {
		title: tr('Settings', 'Einstellungen'),
		language: tr('Language', 'Sprache'),
		languageHint: tr('Saved in this browser only.', 'Wird nur in diesem Browser gespeichert.'),
		importTitle: tr('Import transactions', 'Buchungen importieren'),
		importFile: tr('JSON export', 'JSON-Export'),
		importSubmit: tr('Import', 'Importieren'),
		importChooseFile: tr(
			'Choose a JSON file to import.',
			'Wähle eine JSON-Datei zum Importieren aus.'
		),
		importFailed: tr(
			(file: string, error: string) => `Could not import ${file}: ${error}`,
			(file, error) => `${file} konnte nicht importiert werden: ${error}`
		),
		imported: tr(
			(count: number) => `Imported ${count} ${plural(count, 'transaction', 'transactions')}.`,
			(count) => `${count} ${plural(count, 'Buchung', 'Buchungen')} importiert.`
		),
		deleteTitle: tr('Delete all data', 'Alle Daten löschen'),
		deleteWarningLabel: tr('Warning:', 'Achtung:'),
		deleteWarning: tr(
			'This action is permanent and cannot be undone. All your transactions, budgets, wallets, depots, stocks and bills will be deleted.',
			'Dieser Schritt ist endgültig und kann nicht rückgängig gemacht werden. Alle deine Buchungen, Budgets, Konten, Depots, Aktien und Rechnungen werden gelöscht.'
		),
		/** The word to type; the input is compared against it. */
		deleteWord: tr('delete', 'löschen'),
		deleteTypeBefore: tr('Type', 'Gib'),
		deleteTypeAfter: tr('to confirm:', 'zur Bestätigung ein:'),
		deleteSubmit: tr('Delete everything', 'Alles löschen'),
		deleteConfirm: tr(
			'Are you ABSOLUTELY sure? This will delete all your transactions, budgets, wallets and depots. This action cannot be undone.',
			'Bist du dir GANZ sicher? Damit werden alle deine Buchungen, Budgets, Konten und Depots gelöscht. Das kann nicht rückgängig gemacht werden.'
		),
		deleteFailed: tr(
			'Failed to delete data. Please try again.',
			'Die Daten konnten nicht gelöscht werden. Bitte versuche es erneut.'
		),
		deleted: tr('All data has been deleted.', 'Alle Daten wurden gelöscht.')
	},

	frequency: {
		MONTHLY: tr('Monthly', 'Monatlich'),
		QUARTERLY: tr('Quarterly', 'Vierteljährlich'),
		YEARLY: tr('Yearly', 'Jährlich')
	},

	quickRanges: {
		thisMonth: tr('Since the 1st of this month', 'Seit dem 1. dieses Monats'),
		mtd: tr('MTD', 'Monat'),
		mtdDescription: tr('The last month up to today', 'Der letzte Monat bis heute'),
		thisYear: tr('Since 1 January', 'Seit dem 1. Januar'),
		ytd: tr('YTD', 'Jahr'),
		ytdDescription: tr('The last year up to today', 'Das letzte Jahr bis heute')
	},

	budgetIcons: {
		tag: tr('Tag', 'Etikett'),
		home: tr('Home', 'Zuhause'),
		car: tr('Car', 'Auto'),
		bus: tr('Public transport', 'Öffentliche Verkehrsmittel'),
		plane: tr('Travel', 'Reisen'),
		palm: tr('Holidays', 'Urlaub'),
		bike: tr('Road bike', 'Rennrad'),
		phone: tr('Phone', 'Telefon'),
		wifi: tr('Internet', 'Internet'),
		tv: tr('TV', 'Fernsehen'),
		music: tr('Music', 'Musik'),
		film: tr('Movies', 'Filme'),
		gamepad: tr('Leisure', 'Freizeit'),
		zap: tr('Electricity', 'Strom'),
		flame: tr('Gas / heating', 'Gas / Heizung'),
		utensils: tr('Food', 'Essen'),
		coffee: tr('Coffee', 'Kaffee'),
		cart: tr('Shopping', 'Einkaufen'),
		shirt: tr('Clothing', 'Kleidung'),
		gift: tr('Gifts', 'Geschenke'),
		heart: tr('Health', 'Gesundheit'),
		pill: tr('Medicine', 'Medikamente'),
		dumbbell: tr('Sport', 'Sport'),
		umbrella: tr('Insurance', 'Versicherungen'),
		graduation: tr('Education', 'Bildung'),
		book: tr('Books', 'Bücher'),
		users: tr('Family', 'Familie'),
		piggy: tr('Savings', 'Sparen'),
		card: tr('Card', 'Karte'),
		briefcase: tr('Work', 'Arbeit'),
		wrench: tr('Repairs', 'Reparaturen')
	} as Record<string, Tr<string>>,
	pagination: {
		label: tr('Pagination', 'Seitennavigation'),
		prev: tr('Prev', 'Zurück'),
		next: tr('Next', 'Weiter')
	},

	colors: {
		none: tr('No color', 'Keine Farbe'),
		swatch: tr(
			(color: string) => `Color ${color}`,
			(color) => `Farbe ${color}`
		),
		custom: tr('Custom color', 'Eigene Farbe')
	},
	budgetRow: {
		over: tr(
			(percent: number, over: string) => `${percent}% of the budget: ${over} above it`,
			(percent, over) => `${percent} % des Budgets: ${over} darüber`
		),
		left: tr(
			(percent: number) => `${percent}% of the budget left`,
			(percent) => `${percent} % des Budgets übrig`
		),
		showChildren: tr(
			(name: string) => `Show the sub-budgets of ${name}`,
			(name) => `Unterbudgets von ${name} anzeigen`
		),
		hideChildren: tr(
			(name: string) => `Hide the sub-budgets of ${name}`,
			(name) => `Unterbudgets von ${name} ausblenden`
		)
	},

	debts: {
		add: tr('Add debt', 'Schuld hinzufügen'),
		edit: tr('Edit debt', 'Schuld bearbeiten'),
		saveFailed: tr(
			(error: string) => `Could not save the debt: ${error}`,
			(error) => `Die Schuld konnte nicht gespeichert werden: ${error}`
		),
		direction: tr('Direction', 'Richtung'),
		lent: tr('I lent money', 'Ich habe Geld verliehen'),
		lentHint: tr('(owed to me)', '(man schuldet mir)'),
		borrowed: tr('I borrowed money', 'Ich habe Geld geliehen'),
		borrowedHint: tr('(I owe)', '(ich schulde)'),
		descriptionPlaceholder: tr(
			'Who and what for, e.g. Julia, concert tickets',
			'Wer und wofür, z. B. Julia, Konzertkarten'
		),
		itsAccount: tr('its account', 'sein Konto'),
		goesBack: tr(
			(amount: string, wallet: string) => `${amount} goes back into ${wallet}.`,
			(amount, wallet) => `${amount} fließen zurück auf ${wallet}.`
		),
		takenOut: tr(
			(amount: string, wallet: string) => `${amount} is taken out of ${wallet}.`,
			(amount, wallet) => `${amount} werden von ${wallet} abgezogen.`
		),
		settleConfirm: tr(
			(name: string) => `Settle and remove "${name}"?`,
			(name) => `„${name}“ begleichen und entfernen?`
		),
		settleFailed: tr(
			(name: string, error: string) => `Could not settle "${name}": ${error}`,
			(name, error) => `„${name}“ konnte nicht beglichen werden: ${error}`
		),
		settled: tr(
			(name: string) => `Settled "${name}".`,
			(name) => `„${name}“ beglichen.`
		),
		credit: tr('Credit', 'Forderungen'),
		debt: tr('Debt', 'Schulden'),
		net: tr('Net', 'Saldo'),
		netTitle: tr(
			'Credit minus debt: what the debts add to the total wealth',
			'Forderungen minus Schulden: was die Schulden zum Gesamtvermögen beitragen'
		),
		count: tr(
			(n: number) => `${n} ${plural(n, 'open debt', 'open debts')}`,
			(n) => `${n} ${plural(n, 'offene Schuld', 'offene Schulden')}`
		),
		accountFirst: tr('Add an account first', 'Lege zuerst ein Konto an'),
		noDueDate: tr('No due date', 'Kein Fälligkeitsdatum'),
		owedToMe: tr('Owed to me', 'Verliehen'),
		iOwe: tr('I owe', 'Geliehen'),
		settleItem: tr(
			(name: string) => `Settle ${name}`,
			(name) => `${name} begleichen`
		),
		settleTitle: tr('Settle and remove', 'Begleichen und entfernen'),
		none: tr('No open debts.', 'Keine offenen Schulden.'),
		shared: tr('Use for shared expenses', 'Für gemeinsame Ausgaben'),
		sharedHint: tr(
			'Adds a checkbox to new expenses that splits them, in half or as you like, and books what one of you owes the other here.',
			'Ergänzt neue Ausgaben um ein Kästchen, das sie aufteilt, je zur Hälfte oder nach Wunsch, und hier verbucht, was einer dem anderen schuldet.'
		),
		sharedAccountHint: tr(
			'Settling up and changes made here move money on this account. Shared expenses use the account they were paid from.',
			'Ausgleich und Änderungen hier bewegen Geld auf diesem Konto. Gemeinsame Ausgaben nutzen das Konto, von dem sie bezahlt wurden.'
		),
		settleUpTitle: tr('Settle up', 'Ausgleichen'),
		settleUpName: tr(
			(name: string) => `Settle up "${name}"`,
			(name) => `„${name}“ ausgleichen`
		),
		whoPaid: tr('Who paid', 'Wer hat gezahlt'),
		iPaid: tr('I paid', 'Ich habe gezahlt'),
		iReceived: tr('I received', 'Ich habe bekommen'),
		goesInto: tr(
			(amount: string, wallet: string) => `${amount} goes into ${wallet}.`,
			(amount, wallet) => `${amount} gehen auf ${wallet} ein.`
		),
		addedAmount: tr(
			(amount: string, name: string) => `Added ${amount} to "${name}".`,
			(amount, name) => `${amount} zu „${name}“ hinzugefügt.`
		),
		settledAmount: tr(
			(amount: string, name: string) => `Settled ${amount} of "${name}".`,
			(amount, name) => `${amount} von „${name}“ beglichen.`
		),
		settledUp: tr('Already settled up', 'Bereits ausgeglichen'),
		paidFrom: tr('Paid from account', 'Bezahlt von Konto'),
		paidInto: tr('Paid into account', 'Eingezahlt auf Konto'),
		paidFromHint: tr(
			'The amount is taken from this account until the debt is settled.',
			'Der Betrag wird von diesem Konto abgezogen, bis die Schuld beglichen ist.'
		),
		paidIntoHint: tr(
			'The amount is added to this account until the debt is settled.',
			'Der Betrag wird diesem Konto gutgeschrieben, bis die Schuld beglichen ist.'
		)
	},

	loans: {
		toggle: tr('Interest or monthly payments', 'Zinsen oder monatliche Raten'),
		toggleHint: tr(
			'For a loan, e.g. for a house. Its monthly payment shows up among the bills.',
			'Für einen Kredit, z. B. fürs Haus. Die Monatsrate erscheint bei den Fixkosten.'
		),
		hasPayments: tr(
			'Payments were already booked, so this stays a loan.',
			'Es wurden schon Raten gebucht, deshalb bleibt es ein Kredit.'
		),
		amountOwed: tr('Still owed (€)', 'Noch offen (€)'),
		rateInput: tr('Interest per year (%)', 'Zinsen pro Jahr (%)'),
		installment: tr('Monthly payment (€)', 'Monatsrate (€)'),
		installmentHint: tr(
			(interest: string) => `${interest} of the next one is interest`,
			(interest) => `davon sind zunächst ${interest} Zinsen`
		),
		installmentTooLow: tr(
			(interest: string) => `The monthly payment must cover at least the interest of ${interest}.`,
			(interest) => `Die Monatsrate muss mindestens die Zinsen von ${interest} decken.`
		),
		nextPaymentDate: tr('Next payment', 'Nächste Rate'),
		budget: tr('Budget for the interest', 'Budget für die Zinsen'),
		repaymentBudget: tr('Budget for the repayment', 'Budget für die Tilgung'),
		runsUntil: tr('Runs until', 'Läuft bis'),
		runsUntilHint: tr('E.g. the end of the fixed interest rate', 'Z. B. das Ende der Zinsbindung'),
		paidFromHint: tr(
			'The payments are taken from this account.',
			'Die Raten gehen von diesem Konto ab.'
		),
		outside: tr(
			'The borrowed money did not come into this account',
			'Das geliehene Geld kam nicht auf dieses Konto'
		),
		outsideHint: tr(
			'E.g. because the bank paid the seller, or because the balance of the account already counts it.',
			'Z. B. weil die Bank den Verkäufer bezahlt hat oder das Geld im Kontostand schon enthalten ist.'
		),
		stillOwed: tr('Still owed', 'Noch offen'),
		rate: tr('Interest', 'Zinssatz'),
		perYear: tr(
			(percent: string) => `${percent} per year`,
			(percent) => `${percent} pro Jahr`
		),
		nextPayment: tr(
			(date: string) => `Next payment on ${date}`,
			(date) => `Nächste Rate am ${date}`
		),
		split: tr(
			(interest: string, repayment: string) => `${interest} interest, ${repayment} repayment`,
			(interest, repayment) => `${interest} Zinsen, ${repayment} Tilgung`
		),
		interestUntilThen: tr('Interest until then', 'Zinsen bis dahin'),
		paidOffIn: tr(
			(month: string) => `Paid off in ${month}`,
			(month) => `Abbezahlt im ${month}`
		),
		leftOn: tr(
			(amount: string, date: string) => `${amount} still to pay on ${date}`,
			(amount, date) => `Am ${date} sind noch ${amount} offen`
		),
		neverPaidOff: tr(
			'The monthly payment only covers the interest, so the loan is never paid off.',
			'Die Monatsrate deckt nur die Zinsen, der Kredit wird so nie abbezahlt.'
		),
		noCourse: tr(
			'Add a monthly payment, or interest and an end date, to see how it continues.',
			'Ergänze eine Monatsrate oder Zinsen und ein Enddatum, um den Verlauf zu sehen.'
		),
		paidOff: tr('Paid off', 'Abbezahlt'),
		chartLabel: tr(
			(name: string) => `Expected balance of ${name}`,
			(name) => `Erwarteter Verlauf von ${name}`
		),
		chartDate: tr('Date in the chart', 'Datum im Diagramm'),
		repaidSoFar: tr(
			(amount: string) => `${amount} repaid from today`,
			(amount) => `${amount} ab heute getilgt`
		),
		interestSoFar: tr(
			(amount: string) => `${amount} interest from today`,
			(amount) => `${amount} Zinsen ab heute`
		),
		extraRepayment: tr('Extra repayment', 'Sondertilgung'),
		extraRepaymentFor: tr(
			(name: string) => `Extra repayment for "${name}"`,
			(name) => `Sondertilgung für „${name}“`
		),
		extraRepaymentTooHigh: tr(
			(amount: string) => `Only ${amount} is still owed.`,
			(amount) => `Es sind nur noch ${amount} offen.`
		),
		deleteConfirm: tr(
			(name: string) => `Delete "${name}"? The balance of your account stays as it is.`,
			(name) => `„${name}“ löschen? Dein Kontostand bleibt unverändert.`
		),
		deleted: tr(
			(name: string) => `Deleted "${name}".`,
			(name) => `„${name}“ gelöscht.`
		),
		paid: tr(
			(name: string, split: string, left: string) => `Paid "${name}": ${split}. ${left} left.`,
			(name, split, left) => `„${name}“ bezahlt: ${split}. Noch ${left} offen.`
		),
		payTitle: tr(
			'Book interest and repayment and lower the debt by the repayment',
			'Zinsen und Tilgung buchen und die Schuld um die Tilgung senken'
		),
		rateName: tr(
			(name: string) => `${name} rate`,
			(name) => `${name} Rate`
		),
		repaymentName: tr(
			(name: string) => `${name} repayment`,
			(name) => `${name} Rückzahlung`
		)
	},

	bills: {
		add: tr('Add bill', 'Fixkosten hinzufügen'),
		edit: tr('Edit bill', 'Fixkosten bearbeiten'),
		saveFailed: tr(
			(error: string) => `Could not save the bill: ${error}`,
			(error) => `Die Fixkosten konnten nicht gespeichert werden: ${error}`
		),
		selectMonthError: tr(
			'Please select the month the bill is due in.',
			'Bitte wähle den Monat, in dem die Fixkosten fällig sind.'
		),
		descriptionPlaceholder: tr('Rent, phone, ...', 'Miete, Handy, …'),
		payFailed: tr(
			(name: string, error: string) => `Could not pay "${name}": ${error}`,
			(name, error) => `„${name}“ konnte nicht bezahlt werden: ${error}`
		),
		skipFailed: tr(
			(name: string, error: string) => `Could not skip "${name}": ${error}`,
			(name, error) => `„${name}“ konnte nicht übersprungen werden: ${error}`
		),
		paid: tr(
			(name: string, amount: string, next: string) =>
				`Paid "${name}" (${amount}). Next due ${next}.`,
			(name, amount, next) => `„${name}“ bezahlt (${amount}). Nächste Fälligkeit: ${next}.`
		),
		skipped: tr(
			(name: string, next: string) => `Skipped "${name}". Next due ${next}.`,
			(name, next) => `„${name}“ übersprungen. Nächste Fälligkeit: ${next}.`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the bill "${name}"?`,
			(name) => `Die Fixkosten „${name}“ löschen?`
		),
		dueSoonTitle: tr(
			(date: string) => `Payments due before ${date}, overdue ones included`,
			(date) => `Vor dem ${date} fällige Zahlungen, überfällige eingeschlossen`
		),
		averageTitle: tr(
			'Monthly bills, plus quarterly ones divided by 3 and yearly ones by 12',
			'Monatliche Fixkosten, dazu vierteljährliche geteilt durch 3 und jährliche durch 12'
		),
		skipTitle: tr(
			'Move to next month without a transaction',
			'Ohne Buchung auf den nächsten Monat verschieben'
		),
		skipItem: tr(
			(name: string) => `Skip ${name}`,
			(name) => `${name} überspringen`
		),
		payTitle: tr(
			'Book the transaction and move to next month',
			'Buchung anlegen und auf den nächsten Monat verschieben'
		),
		payItem: tr(
			(name: string) => `Pay ${name}`,
			(name) => `${name} bezahlen`
		),
		pay: tr('Pay', 'Zahlen'),
		none: tr('No bills yet.', 'Noch keine Fixkosten.')
	},
	pensions: {
		add: tr('Add pension', 'Vorsorge hinzufügen'),
		edit: tr('Edit pension', 'Vorsorge bearbeiten'),
		balanceNegative: tr('The balance cannot be negative.', 'Der Stand darf nicht negativ sein.'),
		balanceDateMissing: tr(
			'Please enter the date of the balance.',
			'Bitte gib das Datum des Stands ein.'
		),
		contributionNegative: tr(
			'The monthly contribution cannot be negative.',
			'Der monatliche Beitrag darf nicht negativ sein.'
		),
		growthInvalid: tr(
			'The expected growth must be between -50 % and 50 %.',
			'Das erwartete Wachstum muss zwischen -50 % und 50 % liegen.'
		),
		saveFailed: tr(
			(error: string) => `Could not save the pension: ${error}`,
			(error) => `Die Altersvorsorge konnte nicht gespeichert werden: ${error}`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the pension "${name}"?`,
			(name) => `Die Altersvorsorge „${name}“ löschen?`
		),
		deleteFailed: tr(
			(error: string) => `Could not delete the pension: ${error}`,
			(error) => `Die Altersvorsorge konnte nicht gelöscht werden: ${error}`
		),
		namePlaceholder: tr('Company pension, private pension, ...', 'Betriebsrente, private Rente, …'),
		balance: tr('Current balance (EUR)', 'Aktueller Stand (EUR)'),
		balanceHint: tr(
			'The last value you know, e.g. from the yearly statement.',
			'Der letzte bekannte Wert, z. B. aus der Jahresmitteilung.'
		),
		balanceDate: tr('Balance as of', 'Stand vom'),
		contribution: tr('Monthly contribution (EUR)', 'Monatlicher Beitrag (EUR)'),
		optionalPlaceholder: tr('Optional', 'Optional'),
		growth: tr('Expected annual growth (%)', 'Erwartetes jährliches Wachstum (%)'),
		incomeExplanation: tr(
			(rate: string) =>
				`Rule of thumb: ${rate} of the value at retirement can be withdrawn per year without running out of money for about 30 years. Shown here divided by 12 months.`,
			(rate) =>
				`Faustregel: ${rate} des Werts bei Renteneintritt können pro Jahr entnommen werden, ohne dass das Geld in etwa 30 Jahren aufgebraucht ist. Hier geteilt durch 12 Monate.`
		),
		current: tr('Current', 'Aktuell'),
		currentNote: tr('per month if you stop now', 'im Monat, wenn du jetzt aufhörst'),
		currentExplanation: tr(
			(rate: string) =>
				`What your savings and depots would pay with their value today, at ${rate} a year divided by 12 months, plus the state pension earned so far. Without further contributions or growth.`,
			(rate) =>
				`Was deine Vorsorge und Depots mit ihrem heutigen Wert bringen würden, bei ${rate} Entnahme pro Jahr geteilt durch 12 Monate, plus die bisher erreichte gesetzliche Rente. Ohne weitere Beiträge und ohne weiteres Wachstum.`
		),
		atRetirement: tr('At retirement', 'Zur Rente'),
		monthlyIncome: tr('Monthly income', 'Monatsrente'),
		setYearHint: tr(
			'Set your retirement year under “Retirement plan” to see what your savings are estimated to be worth at retirement and what monthly income they could pay.',
			'Lege unter „Rentenplanung“ dein Jahr des Renteneintritts fest, um zu sehen, wie viel deine Ersparnisse dann voraussichtlich wert sind und welches monatliche Einkommen sie bringen könnten.'
		),
		month: tr('month', 'Monat'),
		perYear: tr('p.a.', 'p. a.'),
		rateTooltip: tr(
			(rate: string) => `${rate} per year / 12`,
			(rate) => `${rate} pro Jahr / 12`
		),
		monthlyPayout: tr('Monthly payout', 'Entnahme/Monat'),
		depotValue: tr('Depot · market value today', 'Depot · heutiger Marktwert'),
		depotsFootnote: tr(
			'Depots are already part of total wealth on the dashboard; here they only add to the estimate. Their plan and the checkbox are edited on the Accounts page.',
			'Depots sind auf der Übersicht bereits Teil des Gesamtvermögens; hier fließen sie nur in die Schätzung ein. Ihr Sparplan und das Häkchen werden auf der Seite Konten bearbeitet.'
		),
		none: tr('No pensions yet.', 'Noch keine Altersvorsorge.'),
		depotHint: tr(
			'A depot meant for retirement can be added here too: tick "Count towards retirement" when editing it on the Accounts page.',
			'Ein Depot für die Rente kann hier ebenfalls erscheinen: Setze beim Bearbeiten auf der Seite Konten das Häkchen „Zur Altersvorsorge zählen“.'
		),
		type: tr('Type', 'Art'),
		types: {
			SAVINGS: tr('Savings with a balance', 'Vorsorge mit Guthaben'),
			STATE: tr('State pension', 'Gesetzliche Rente')
		},
		guaranteed: tr('Current pension per month (EUR)', 'Bisher erreichte Rente im Monat (EUR)'),
		guaranteedHint: tr(
			'What you would get from the payments made so far.',
			'Was dir aus den bisherigen Beiträgen zusteht.'
		),
		projected: tr('Projected pension per month (EUR)', 'Voraussichtliche Rente im Monat (EUR)'),
		projectedHint: tr(
			'What you would get with contributions until retirement.',
			'Was du mit weiteren Beiträgen bis zur Rente bekommst.'
		),
		statementDate: tr('Statement of', 'Bescheid vom'),
		stateInvalid: tr(
			'The projected pension must be greater than zero and not below the current one.',
			'Die voraussichtliche Rente muss größer als null und darf nicht kleiner als die bisher erreichte sein.'
		),
		projectedPerMonth: tr('projected per month', 'voraussichtlich pro Monat'),
		earnedSoFar: tr(
			(amount: string) => `${amount} earned so far`,
			(amount) => `${amount} bisher erreicht`
		)
	},

	plan: {
		title: tr('Retirement plan', 'Rentenplanung'),
		retirementYear: tr('Year of retirement', 'Jahr des Renteneintritts'),
		retirementYearPlaceholder: tr('e.g. 2055', 'z. B. 2055'),
		retirementYearInvalid: tr(
			(min: number, max: number) =>
				`The retirement year must be a whole number between ${min} and ${max}.`,
			(min, max) =>
				`Das Jahr des Renteneintritts muss eine ganze Zahl zwischen ${min} und ${max} sein.`
		),
		targetIncome: tr('Target monthly income (EUR)', 'Gewünschtes Monatseinkommen (EUR)'),
		targetIncomeHint: tr(
			'What you want to live on per month in retirement, state pension included.',
			'Wovon du in der Rente im Monat leben möchtest, inklusive gesetzlicher Rente.'
		),
		targetIncomeToday: tr(
			(inflation: string, today: string) =>
				`At ${inflation} inflation, this equals ${today} today.`,
			(inflation, today) => `Bei ${inflation} Inflation entspricht das heute ${today}.`
		),
		targetIncomeInvalid: tr(
			'The target income must be greater than zero.',
			'Das gewünschte Einkommen muss größer als null sein.'
		),
		goals: tr('Tiles to show', 'Angezeigte Kacheln'),
		goalHints: {
			coast: tr('give up saving, keep working', 'Sparen aufgeben, weiter arbeiten'),
			barista: tr('give up the career for an easier job', 'Karriere gegen leichteren Job tauschen'),
			lean: tr(
				'give up working, with less until retirement',
				'Arbeiten aufgeben, bis zur Rente mit weniger'
			),
			fire: tr('give up working, with your full target', 'Arbeiten aufgeben, mit vollem Einkommen'),
			retirement: tr('work and save as planned', 'wie geplant arbeiten und sparen')
		},
		baristaIncome: tr('Monthly income from that job (EUR)', 'Monatseinkommen aus diesem Job (EUR)'),
		baristaIncomeMissing: tr(
			'Enter an amount to see the tile.',
			'Gib einen Betrag ein, um die Kachel zu sehen.'
		),
		baristaIncomeInvalid: tr(
			'The income from the barista job must be greater than zero.',
			'Das Einkommen aus dem Barista-Job muss größer als null sein.'
		),
		savedHint: tr(
			'Changes apply right away. Which tiles you see is saved in this browser only.',
			'Änderungen gelten sofort. Welche Kacheln du siehst, wird nur in diesem Browser gespeichert.'
		),
		loadFailed: tr(
			(error: string) => `Could not load your retirement plan: ${error}`,
			(error) => `Deine Rentenplanung konnte nicht geladen werden: ${error}`
		),
		saveFailed: tr(
			(error: string) => `Could not save your retirement plan: ${error}`,
			(error) => `Deine Rentenplanung konnte nicht gespeichert werden: ${error}`
		)
	},

	// The tiles are milestones on the way to retirement. Each explanation starts
	// with what the user can give up, then what that pays, then how it is counted.
	milestones: {
		fromToday: tr('a month from today', 'im Monat ab heute'),
		fromYear: tr(
			(year: number) => `a month from ${year}`,
			(year) => `im Monat ab ${year}`
		),
		reachedIn: tr(
			(year: number) => `goal reached in ${year}`,
			(year) => `Ziel ${year} erreicht`
		),
		never: tr(
			(percent: number, year: number) => `goal not reached, ${percent}\u00a0% by ${year}`,
			(percent, year) => `Ziel nicht erreicht, ${percent}\u00a0% bis ${year}`
		),
		notIncluded: tr(
			'Not included: inflation, taxes, health insurance and deductions for retiring early.',
			'Nicht enthalten: Inflation, Steuern, Krankenversicherung und Abschläge bei früherem Rentenbeginn.'
		),
		setTarget: tr(
			'Set a target monthly income under “Retirement plan” to see when you reach your goal.',
			'Lege unter „Rentenplanung“ ein gewünschtes Monatseinkommen fest, um zu sehen, wann du dein Ziel erreichst.'
		)
	},

	coast: {
		title: tr('Coast FIRE', 'Coast FIRE'),
		reachedNote: tr('you could stop saving', 'du könntest aufhören zu sparen'),
		giveUp: tr(
			'You give up saving: you keep your job but pay nothing more in.',
			'Du gibst das Sparen auf: Du arbeitest weiter, zahlst aber nichts mehr ein.'
		),
		income: tr(
			(income: string, year: number) =>
				`Starting today, you would get about ${income} a month from ${year} on.`,
			(income, year) => `Ab heute umgesetzt, bekommst du ab ${year} etwa ${income} im Monat.`
		),
		details: tr(
			(rate: string) =>
				`Savings and depots keep growing until retirement, then pay out ${rate} a year. The state pension counts as far as you have earned it.`,
			(rate) =>
				`Vorsorge und Depots wachsen bis zur Rente weiter und zahlen dann ${rate} pro Jahr aus. Die gesetzliche Rente zählt, soweit du sie schon erreicht hast.`
		)
	},

	barista: {
		title: tr('Barista FIRE', 'Barista FIRE'),
		reachedNote: tr('an easier job would do', 'ein leichterer Job würde reichen'),
		giveUp: tr(
			'You give up your career: an easier job plus your depots is enough.',
			'Du gibst die Karriere auf: Ein leichterer Job plus deine Depots reicht.'
		),
		income: tr(
			(depots: string, job: string, total: string) =>
				`Starting today, you would get about ${depots} a month from your depots and ${job} from the job, ${total} together.`,
			(depots, job, total) =>
				`Ab heute umgesetzt, bekommst du etwa ${depots} im Monat aus deinen Depots und ${job} aus dem Job, zusammen ${total}.`
		),
		details: tr(
			(rate: string) =>
				`The percentage is how much of the rest of your target, after the job, your depots pay at ${rate} a year.`,
			(rate) =>
				`Der Prozentwert zeigt, wie viel vom Rest deines Wunscheinkommens, nach Abzug des Jobs, deine Depots bei ${rate} Entnahme pro Jahr bringen.`
		)
	},

	lean: {
		title: tr('Lean FIRE', 'Lean FIRE'),
		reachedNote: tr('you could stop working, on less', 'du könntest mit weniger aufhören'),
		giveUp: tr(
			'You give up working, and live on less until retirement.',
			'Du gibst das Arbeiten auf und lebst bis zur Rente von weniger.'
		),
		income: tr(
			(now: string, later: string, year: number) =>
				`Starting today, you would get about ${now} a month from your depots, and about ${later} from ${year} on.`,
			(now, later, year) =>
				`Ab heute umgesetzt, bekommst du etwa ${now} im Monat aus deinen Depots und ab ${year} etwa ${later}.`
		),
		whenReached: tr(
			(year: number, now: string, target: string, retirement: number) =>
				`In ${year} you could stop working on ${now} a month and still reach ${target} in ${retirement} with your pensions.`,
			(year, now, target, retirement) =>
				`${year} könntest du mit ${now} im Monat aufhören zu arbeiten und würdest ${retirement} mit deiner Vorsorge trotzdem ${target} erreichen.`
		),
		today: tr(
			(now: string, later: string, year: number) =>
				`Today it would be ${now} a month, and ${later} from ${year} on.`,
			(now, later, year) => `Heute wären es ${now} im Monat und ab ${year} ${later}.`
		),
		details: tr(
			(rate: string) =>
				`Your depots pay ${rate} a year and stop growing, because you take the growth out. Your pensions are added at retirement: they keep growing, but nothing more is paid in.`,
			(rate) =>
				`Deine Depots zahlen ${rate} pro Jahr aus und wachsen nicht weiter, weil du das Wachstum entnimmst. Zur Rente kommt deine Vorsorge dazu: Sie wächst weiter, aber ohne neue Beiträge.`
		)
	},

	fire: {
		title: tr('FIRE', 'FIRE'),
		reachedNote: tr('you could stop working', 'du könntest aufhören zu arbeiten'),
		giveUp: tr(
			'You give up working, with your full target income from day one.',
			'Du gibst das Arbeiten auf, mit deinem vollen Wunscheinkommen ab dem ersten Tag.'
		),
		income: tr(
			(now: string, later: string, year: number) =>
				`Starting today, you would get about ${now} a month from your depots, and about ${later} from ${year} on, when your pensions are added.`,
			(now, later, year) =>
				`Ab heute umgesetzt, bekommst du etwa ${now} im Monat aus deinen Depots und ab ${year}, wenn deine Vorsorge dazukommt, etwa ${later}.`
		),
		whenReached: tr(
			(now: string, year: number, target: string, retirement: number, later: string) =>
				`Today you would get ${now} a month, in ${year} you would reach ${target}, and in ${retirement} you would get ${later} with your pensions.`,
			(now, year, target, retirement, later) =>
				`Heute würdest du ${now} im Monat bekommen, ${year} würdest du ${target} erreichen und ${retirement} mit deiner Vorsorge ${later} bekommen.`
		),
		details: tr(
			(rate: string) =>
				`Only depots that count towards retirement are included, at ${rate} a year: pensions do not pay out before retirement.`,
			(rate) =>
				`Es zählen nur Depots, die zur Altersvorsorge gehören, bei ${rate} Entnahme pro Jahr: Renten zahlen vorher nichts aus.`
		)
	},

	retirement: {
		title: tr('Retirement', 'Rente'),
		asPlanned: tr(
			(year: number) => `from ${year}, as planned`,
			(year) => `ab ${year}, wie geplant`
		),
		giveUp: tr(
			'Nothing left to give up: you work and save as planned until retirement, then everything pays out.',
			'Nichts mehr aufzugeben: Du arbeitest und sparst wie geplant bis zur Rente, dann zahlt alles aus.'
		),
		income: tr(
			(income: string, year: number) => `You would get about ${income} a month from ${year} on.`,
			(income, year) => `Ab ${year} bekommst du etwa ${income} im Monat.`
		),
		details: tr(
			(rate: string) =>
				`Savings and depots pay out ${rate} of their value at retirement per year, which should last about 30 years. The projected state pension is added.`,
			(rate) =>
				`Vorsorge und Depots zahlen pro Jahr ${rate} ihres Werts bei Renteneintritt aus, was etwa 30 Jahre reichen sollte. Dazu kommt die voraussichtliche gesetzliche Rente.`
		)
	},

	assets: {
		add: tr('Add asset', 'Sachwert hinzufügen'),
		edit: tr('Edit asset', 'Sachwert bearbeiten'),
		total: tr('Total value', 'Gesamtwert'),
		totalTitle: tr(
			'The last valuations of all assets; they count towards total wealth on the dashboard.',
			'Die letzten Bewertungen aller Sachwerte; sie zählen auf der Übersicht zum Gesamtvermögen.'
		),
		type: tr('Type', 'Art'),
		types: {
			REAL_ESTATE: tr('Real estate', 'Immobilie'),
			VEHICLE: tr('Vehicle', 'Fahrzeug'),
			OTHER: tr('Other', 'Sonstiges')
		},
		descriptionPlaceholder: tr('Flat in Berlin, car, ...', 'Wohnung in Berlin, Auto, …'),
		value: tr('Value (EUR)', 'Wert (EUR)'),
		valueHint: tr(
			'What it would fetch today, by your own estimate.',
			'Was es heute einbringen würde, nach deiner Schätzung.'
		),
		valuationDate: tr('Valued on', 'Bewertet am'),
		valueNegative: tr('The value cannot be negative.', 'Der Wert darf nicht negativ sein.'),
		valuationDateMissing: tr(
			'Please enter the date of the valuation.',
			'Bitte gib das Datum der Bewertung ein.'
		),
		saveFailed: tr(
			(error: string) => `Could not save the asset: ${error}`,
			(error) => `Der Sachwert konnte nicht gespeichert werden: ${error}`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the asset "${name}"?`,
			(name) => `Den Sachwert „${name}“ löschen?`
		),
		deleteFailed: tr(
			(error: string) => `Could not delete the asset: ${error}`,
			(error) => `Der Sachwert konnte nicht gelöscht werden: ${error}`
		),
		dragHint: tr(
			'Drag an asset to change the order.',
			'Ziehe einen Sachwert, um die Reihenfolge zu ändern.'
		),
		dragToReorder: tr('Drag to reorder', 'Ziehen zum Sortieren'),
		orderFailed: tr(
			(error: string) => `Could not save the order: ${error}`,
			(error) => `Die Reihenfolge konnte nicht gespeichert werden: ${error}`
		),
		none: tr(
			'No assets yet. Add a property, a vehicle or anything else of value you own: it counts towards your total wealth.',
			'Noch keine Sachwerte. Füge eine Immobilie, ein Fahrzeug oder etwas anderes von Wert hinzu: Es zählt zu deinem Gesamtvermögen.'
		)
	},

	tags: {
		add: tr('Add tag', 'Tag hinzufügen'),
		edit: tr('Edit tag', 'Tag bearbeiten'),
		saveFailed: tr(
			(error: string) => `Could not save the tag: ${error}`,
			(error) => `Der Tag konnte nicht gespeichert werden: ${error}`
		),
		deleteConfirm: tr(
			(name: string, count: number) =>
				`Delete the tag "${name}"?` +
				(count > 0
					? ` It is removed from ${count} ${plural(count, 'transaction', 'transactions')}.`
					: ''),
			(name, count) =>
				`Den Tag „${name}“ löschen?` +
				(count > 0
					? ` Er wird von ${count} ${plural(count, 'Buchung', 'Buchungen')} entfernt.`
					: '')
		),
		deleteFailed: tr(
			(error: string) => `Could not delete the tag: ${error}`,
			(error) => `Der Tag konnte nicht gelöscht werden: ${error}`
		),
		previewName: tr('Tag', 'Tag'),
		namePlaceholder: tr('Holiday, Car, Gifts, ...', 'Urlaub, Auto, Geschenke, …'),
		color: tr('Color', 'Farbe'),
		usedBy: tr(
			(count: number) => `Used by ${count} ${plural(count, 'transaction', 'transactions')}.`,
			(count) => `Verwendet in ${count} ${plural(count, 'Buchung', 'Buchungen')}.`
		),
		showThem: tr('Show them', 'Anzeigen'),
		unused: tr('Not used by any transaction yet.', 'Noch in keiner Buchung verwendet.'),
		intro: tr(
			'Tags label transactions across budgets and accounts. Click a tag to edit it.',
			'Tags kennzeichnen Buchungen über Budgets und Konten hinweg. Klicke auf einen Tag, um ihn zu bearbeiten.'
		),
		none: tr(
			'No tags yet. Add one, then pick it when booking or editing a transaction.',
			'Noch keine Tags. Lege einen an und wähle ihn beim Buchen oder Bearbeiten einer Buchung aus.'
		)
	},

	transactions: {
		add: tr('Add transaction', 'Buchung hinzufügen'),
		edit: tr('Edit transaction', 'Buchung bearbeiten'),
		loadFailed: tr(
			(error: string) => `Could not load the transaction: ${error}`,
			(error) => `Die Buchung konnte nicht geladen werden: ${error}`
		),
		saveFailed: tr(
			(error: string) => `Could not save the transaction: ${error}`,
			(error) => `Die Buchung konnte nicht gespeichert werden: ${error}`
		),
		selectBudgetError: tr(
			'Please select a budget or savings goal.',
			'Bitte wähle ein Budget oder Sparziel aus.'
		),
		budgetOrGoal: tr('Budget or goal', 'Budget oder Ziel'),
		selectBudgetOrGoal: tr('Select budget or goal', 'Budget oder Ziel auswählen'),
		deleteConfirm: tr(
			'Are you sure you want to delete this transaction?',
			'Möchtest du diese Buchung wirklich löschen?'
		),
		deleteFailed: tr('Failed to delete transaction', 'Die Buchung konnte nicht gelöscht werden'),
		descriptionPlaceholder: tr('Grocery shopping...', 'Lebensmitteleinkauf …'),
		type: tr('Type', 'Art'),
		shared: tr('Shared', 'Gemeinsam'),
		paidBy: tr('Paid by', 'Bezahlt von'),
		paidByMe: tr('me', 'mir'),
		paidByPartner: tr('partner', 'Partner'),
		myPart: tr('My part', 'Mein Anteil'),
		partnerPart: tr(
			(amount: string) => `Partner's part ${amount}`,
			(amount) => `Anteil Partner ${amount}`
		),
		percent: tr(
			(n: number) => `${n}%`,
			(n) => `${n} %`
		),
		splitHalf: tr('Split in half', 'Je zur Hälfte'),
		splitAllPartner: tr(
			'All for my partner, who owes me the full amount',
			'Alles für den Partner, der mir den vollen Betrag schuldet'
		),
		splitAllMe: tr(
			'All for me, I owe my partner the full amount',
			'Alles für mich, ich schulde dem Partner den vollen Betrag'
		),
		owedToYou: tr(
			(amount: string) => `you're owed ${amount}`,
			(amount) => `du bekommst ${amount}`
		),
		youOwe: tr(
			(amount: string) => `you owe ${amount}`,
			(amount) => `du schuldest ${amount}`
		),
		even: tr('even', 'ausgeglichen'),
		centToMe: tr('Move the extra cent to me', 'Den übrigen Cent mir zuteilen'),
		centToPartner: tr('Move the extra cent to my partner', 'Den übrigen Cent dem Partner zuteilen'),
		partOutOfRange: tr(
			'Your part has to be between 0 and the full amount.',
			'Dein Anteil muss zwischen 0 und dem vollen Betrag liegen.'
		),
		partAllMine: tr(
			'You paid and it is all yours, so nothing is shared. Untick "Shared" to save it.',
			'Du hast bezahlt und alles ist für dich, also gibt es nichts zu teilen. Entferne das Häkchen bei „Gemeinsam“, um zu speichern.'
		),
		partNoneMine: tr(
			'Your partner paid and none of it is yours, so there is nothing to record.',
			'Dein Partner hat bezahlt und nichts davon ist für dich, also gibt es nichts zu buchen.'
		),
		expense: tr('Expense', 'Ausgabe'),
		income: tr('Income', 'Einnahme'),
		addTag: tr(
			(name: string) => `Add ${name}`,
			(name) => `${name} hinzufügen`
		),
		removeTag: tr(
			(name: string) => `Remove ${name}`,
			(name) => `${name} entfernen`
		),
		count: tr(
			(n: number) => `${n} ${plural(n, 'transaction', 'transactions')}`,
			(n) => `${n} ${plural(n, 'Buchung', 'Buchungen')}`
		),
		sum: tr('Sum', 'Summe'),
		perPage: tr('Per page', 'Pro Seite'),
		addShort: tr('Add Tx', 'Buchen'),
		selected: tr(
			(n: number) => `${n} selected`,
			(n) => `${n} ausgewählt`
		),
		bulkHint: tr(
			'Click a tag to add or remove it:',
			'Klicke auf einen Tag, um ihn hinzuzufügen oder zu entfernen:'
		),
		bulkRemove: tr(
			(name: string) => `Remove ${name} from the selected transactions`,
			(name) => `${name} von den ausgewählten Buchungen entfernen`
		),
		bulkAdd: tr(
			(name: string) => `Add ${name} to the selected transactions`,
			(name) => `${name} zu den ausgewählten Buchungen hinzufügen`
		),
		createTags: tr('Create tags', 'Lege Tags an'),
		createTagsAfter: tr('to label the selection.', 'um die Auswahl zu kennzeichnen.'),
		selectAll: tr(
			'Select all transactions on this page',
			'Alle Buchungen auf dieser Seite auswählen'
		),
		select: tr(
			(name: string) => `Select ${name}`,
			(name) => `${name} auswählen`
		),
		expand: tr(
			(name: string) => `Show the transactions of ${name}`,
			(name) => `Buchungen von ${name} anzeigen`
		),
		collapse: tr(
			(name: string) => `Hide the transactions of ${name}`,
			(name) => `Buchungen von ${name} ausblenden`
		),
		pending: tr('pending', 'ausstehend'),
		none: tr('No transactions found.', 'Keine Buchungen gefunden.'),
		noTagsBefore: tr('No tags yet:', 'Noch keine Tags:'),
		noTagsLink: tr('create some on the Tags page', 'lege welche auf der Tags-Seite an')
	},
	bulkEdit: {
		unchanged: tr('Unchanged', 'Unverändert'),
		confirmTitle: tr('Save changes?', 'Änderungen speichern?'),
		setBudget: tr(
			(name: string, n: number) =>
				`This sets the budget to “${name}” on ${n} ${plural(n, 'transaction', 'transactions')}.`,
			(name, n) =>
				`Das Budget wird bei ${n} ${plural(n, 'Buchung', 'Buchungen')} auf „${name}“ gesetzt.`
		),
		setGoal: tr(
			(name: string, n: number) =>
				`This sets the savings goal to “${name}” on ${n} ${plural(n, 'transaction', 'transactions')}.`,
			(name, n) =>
				`Das Sparziel wird bei ${n} ${plural(n, 'Buchung', 'Buchungen')} auf „${name}“ gesetzt.`
		),
		setAccount: tr(
			(name: string, n: number) =>
				`This sets the account to “${name}” on ${n} ${plural(n, 'transaction', 'transactions')}.`,
			(name, n) =>
				`Das Konto wird bei ${n} ${plural(n, 'Buchung', 'Buchungen')} auf „${name}“ gesetzt.`
		),
		addTag: tr(
			(name: string, n: number) =>
				`This adds the tag “${name}” to ${n} ${plural(n, 'transaction', 'transactions')}.`,
			(name, n) => `Der Tag „${name}“ wird ${n} ${plural(n, 'Buchung', 'Buchungen')} hinzugefügt.`
		),
		removeTag: tr(
			(name: string, n: number) =>
				`This removes the tag “${name}” from ${n} ${plural(n, 'transaction', 'transactions')}.`,
			(name, n) => `Der Tag „${name}“ wird von ${n} ${plural(n, 'Buchung', 'Buchungen')} entfernt.`
		),
		keepTag: tr(
			(name: string) => `Leave ${name} as it is`,
			(name) => `${name} unverändert lassen`
		),
		withoutAccount: tr(
			(n: number) =>
				`${n} ${plural(n, 'transaction', 'transactions')} paid by your partner ${plural(n, 'has', 'have')} no account to change.`,
			(n) =>
				`${n} vom Partner bezahlte ${plural(n, 'Buchung hat', 'Buchungen haben')} kein Konto, das geändert werden könnte.`
		),
		saveFailed: tr(
			(error: string) => `Could not save the changes: ${error}`,
			(error) => `Die Änderungen konnten nicht gespeichert werden: ${error}`
		)
	},
	budgets: {
		add: tr('Add budget', 'Budget hinzufügen'),
		edit: tr('Edit budget', 'Budget bearbeiten'),
		limitPositive: tr('Budget must be greater than zero.', 'Das Budget muss größer als null sein.'),
		saveFailed: tr(
			(error: string) => `Could not save the budget: ${error}`,
			(error) => `Das Budget konnte nicht gespeichert werden: ${error}`
		),
		namePlaceholder: tr('Groceries, rent, ...', 'Lebensmittel, Miete, …'),
		limit: tr('Budget (EUR)', 'Budget (EUR)'),
		parent: tr('Parent', 'Übergeordnet'),
		noParent: tr('None (top level)', 'Keins (oberste Ebene)'),
		icon: tr('Icon', 'Symbol'),
		topLevel: tr('Top level', 'Oberste Ebene'),
		breakdown: tr(
			(own: string, children: string) => `Own ${own} + sub-budgets ${children}`,
			(own, children) => `Eigenes ${own} + Unterbudgets ${children}`
		),
		childrenFirst: tr(
			'Move or delete its sub-budgets first',
			'Verschiebe oder lösche zuerst die Unterbudgets'
		),
		cannotDelete: tr(
			'Only an empty budget without transactions or recurring income can be deleted',
			'Nur ein leeres Budget ohne Buchungen und wiederkehrende Einnahmen kann gelöscht werden'
		),
		changeFailed: tr(
			(name: string, error: string) => `Could not change "${name}": ${error}`,
			(name, error) => `„${name}“ konnte nicht geändert werden: ${error}`
		),
		hid: tr(
			(name: string) => `Hid "${name}".`,
			(name) => `„${name}“ ausgeblendet.`
		),
		showed: tr(
			(name: string) => `Showed "${name}".`,
			(name) => `„${name}“ eingeblendet.`
		),
		recalcConfirm: tr(
			'Recalculate all budget balances from the transactions?',
			'Alle Budgetstände aus den Buchungen neu berechnen?'
		),
		recalculated: tr('Recalculated all budget balances.', 'Alle Budgetstände neu berechnet.'),
		recalcTitle: tr(
			'Recalculate budget balances from the transactions',
			'Budgetstände aus den Buchungen neu berechnen'
		),
		recalcLabel: tr('Recalculate budget balances', 'Budgetstände neu berechnen'),
		orderFailed: tr(
			(error: string) => `Could not save the order: ${error}`,
			(error) => `Die Reihenfolge konnte nicht gespeichert werden: ${error}`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the budget "${name}"?`,
			(name) => `Das Budget „${name}“ löschen?`
		),
		deleteFailed: tr(
			(name: string, error: string) => `Could not delete "${name}": ${error}`,
			(name, error) => `„${name}“ konnte nicht gelöscht werden: ${error}`
		),
		limitsTitle: tr('The limits of all budgets', 'Die Limits aller Budgets'),
		balance: tr('Balance', 'Stand'),
		dragHint: tr(
			'Drag a budget by its handle to move it among its siblings.',
			'Ziehe ein Budget am Griff, um es unter seinen Geschwistern zu verschieben.'
		),
		move: tr('Move', 'Verschieben'),
		dragToReorder: tr('Drag to reorder', 'Ziehen zum Sortieren'),
		expand: tr(
			(name: string) => `Expand ${name}`,
			(name) => `${name} aufklappen`
		),
		collapse: tr(
			(name: string) => `Collapse ${name}`,
			(name) => `${name} zuklappen`
		),
		hidden: tr('hidden', 'ausgeblendet'),
		none: tr('No budgets yet.', 'Noch keine Budgets.'),
		includesChildren: tr(
			(n: number) => `includes ${n} ${plural(n, 'sub-budget', 'sub-budgets')}`,
			(n) => `enthält ${n} ${plural(n, 'Unterbudget', 'Unterbudgets')}`
		),
		hideTitle: tr(
			'Hide: not offered when booking transactions',
			'Ausblenden: wird beim Buchen nicht mehr angeboten'
		),
		hiddenTitle: tr(
			'Hidden: click to offer it again when booking',
			'Ausgeblendet: klicken, um es beim Buchen wieder anzubieten'
		),
		hide: tr('Hide budget', 'Budget ausblenden'),
		show: tr('Show budget', 'Budget einblenden'),
		detailsFailed: tr(
			(error: string) => `Could not load the details: ${error}`,
			(error) => `Die Details konnten nicht geladen werden: ${error}`
		),
		totalSpent: tr('Total spent', 'Insgesamt ausgegeben'),
		averageTitle: tr(
			(month: string) => `Average spending of the months since ${month}, at most the last 12`,
			(month) => `Durchschnittliche Ausgaben der Monate seit ${month}, höchstens der letzten 12`
		),
		averagePerMonth: tr('Average per month', 'Durchschnitt pro Monat'),
		since: tr(
			(month: string) => `since ${month}`,
			(month) => `seit ${month}`
		),
		lastMonths: tr('Last 12 months', 'Letzte 12 Monate'),
		recent: tr('Recent transactions', 'Letzte Buchungen'),
		viewAll: tr('View all transactions', 'Alle Buchungen anzeigen'),
		noTransactions: tr(
			'No transactions in this budget yet.',
			'Noch keine Buchungen in diesem Budget.'
		)
	},

	accounts: {
		add: tr('Add account', 'Konto hinzufügen'),
		edit: tr('Edit account', 'Konto bearbeiten'),
		linkMissing: tr(
			'Please select a linked wallet and a linked budget.',
			'Bitte wähle ein verknüpftes Konto und ein verknüpftes Budget aus.'
		),
		saveFailed: tr(
			(error: string) => `Could not save the account: ${error}`,
			(error) => `Das Konto konnte nicht gespeichert werden: ${error}`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the account "${name}"?`,
			(name) => `Das Konto „${name}“ löschen?`
		),
		deleteFailed: tr(
			(error: string) => `Could not delete the account: ${error}`,
			(error) => `Das Konto konnte nicht gelöscht werden: ${error}`
		),
		type: tr('Type', 'Art'),
		wallet: tr('Wallet', 'Konto'),
		depot: tr('Depot', 'Depot'),
		typeFixed: tr(
			'The type of an existing account cannot be changed.',
			'Die Art eines bestehenden Kontos kann nicht geändert werden.'
		),
		walletPlaceholder: tr('Cash, Revolut, Sparkasse, ...', 'Bargeld, Revolut, Sparkasse, …'),
		depotPlaceholder: tr('My depot', 'Mein Depot'),
		colorHint: tr(
			'Shown as a subtle accent wherever the account appears.',
			'Wird als dezenter Akzent überall dort gezeigt, wo das Konto erscheint.'
		),
		linkedWallet: tr('Linked wallet', 'Verknüpftes Konto'),
		selectWallet: tr('Select wallet', 'Konto auswählen'),
		linkedBudget: tr('Linked budget', 'Verknüpftes Budget'),
		estimateHint: tr(
			'Only used for the estimate at retirement shown on the depot.',
			'Wird nur für die Schätzung zum Renteneintritt im Depot verwendet.'
		),
		countsTowardsRetirement: tr('Count towards retirement', 'Zur Altersvorsorge zählen'),
		countsTowardsRetirementHint: tr(
			'Lists the depot on the Pensions page and adds its estimate to the totals there.',
			'Zeigt das Depot auf der Seite Altersvorsorge und rechnet seine Schätzung in die Summen dort ein.'
		),
		taxRate: tr('Expected tax (%)', 'Erwartete Steuer (%)'),
		taxBase: tr('Applies to', 'Bezogen auf'),
		taxOnGain: tr('Gain', 'Gewinn'),
		taxOnFullValue: tr('Whole value', 'Gesamter Wert'),
		taxHint: tr(
			'Only used for the tax estimate on the depot. Equity ETFs: about 18.5 % of the gain, single stocks about 26 %. Altersvorsorgedepot: your personal tax rate on the whole value.',
			'Wird nur für die Steuerschätzung im Depot verwendet. Aktien-ETFs: etwa 18,5 % des Gewinns, Einzelaktien etwa 26 %. Altersvorsorgedepot: dein persönlicher Steuersatz auf den gesamten Wert.'
		),
		taxRateInvalid: tr(
			'The expected tax must be between 0 % and 100 %.',
			'Die erwartete Steuer muss zwischen 0 % und 100 % liegen.'
		),
		deleteTitle: tr('Delete this account', 'Dieses Konto löschen'),
		recalcConfirm: tr(
			'Recalculate all wallet balances from the transactions and debts?',
			'Alle Kontostände aus den Buchungen und Schulden neu berechnen?'
		),
		recalcFailed: tr(
			(error: string) => `Could not recalculate the balances: ${error}`,
			(error) => `Die Kontostände konnten nicht neu berechnet werden: ${error}`
		),
		recalculated: tr('Recalculated all wallet balances.', 'Alle Kontostände neu berechnet.'),
		recalcTitle: tr(
			'Recalculate wallet balances from the transactions',
			'Kontostände aus den Buchungen neu berechnen'
		),
		recalcLabel: tr('Recalculate wallet balances', 'Kontostände neu berechnen'),
		wallets: tr('Wallets', 'Konten'),
		depots: tr('Depots', 'Depots'),
		gainTitle: tr(
			'Unrealized gain: current value minus the cost of the shares held',
			'Nicht realisierter Gewinn: aktueller Wert abzüglich der Kosten der gehaltenen Anteile'
		),
		showTransactions: tr('Show transactions', 'Buchungen anzeigen'),
		openDepot: tr('Open depot', 'Depot öffnen'),
		dragHint: tr(
			'Drag a wallet or depot to change the order, here and on the dashboard.',
			'Ziehe ein Konto oder Depot, um die Reihenfolge zu ändern – hier und auf der Übersicht.'
		),
		dragToReorder: tr('Drag to reorder', 'Ziehen zum Sortieren'),
		orderFailed: tr(
			(error: string) => `Could not save the order: ${error}`,
			(error) => `Die Reihenfolge konnte nicht gespeichert werden: ${error}`
		),
		none: tr('No accounts yet.', 'Noch keine Konten.'),
		cannotDelete: tr(
			'Only an empty wallet without transactions or incomes can be deleted',
			'Nur ein leeres Konto ohne Buchungen und Einnahmen kann gelöscht werden'
		)
	},

	income: {
		add: tr('Add income', 'Einnahme hinzufügen'),
		edit: tr('Edit income', 'Einnahme bearbeiten'),
		selectMonthError: tr(
			'Please select the month the income is due in.',
			'Bitte wähle den Monat, in dem die Einnahme fällig ist.'
		),
		noShares: tr(
			'Please add at least one budget or savings goal.',
			'Bitte füge mindestens ein Budget oder Sparziel hinzu.'
		),
		shareBudgetMissing: tr(
			'Please select a budget or savings goal for every share.',
			'Bitte wähle für jeden Anteil ein Budget oder Sparziel aus.'
		),
		sharePositive: tr(
			'Every share must be greater than zero.',
			'Jeder Anteil muss größer als null sein.'
		),
		unassignedError: tr(
			(amount: string) => `${amount} is not assigned to a budget yet.`,
			(amount) => `${amount} sind noch keinem Budget zugeordnet.`
		),
		overError: tr(
			(amount: string) => `The shares are ${amount} more than the amount.`,
			(amount) => `Die Anteile sind ${amount} höher als der Betrag.`
		),
		saveFailed: tr(
			(error: string) => `Could not save the income: ${error}`,
			(error) => `Die Einnahme konnte nicht gespeichert werden: ${error}`
		),
		descriptionPlaceholder: tr('Salary, rent received, ...', 'Gehalt, Mieteinnahmen, …'),
		split: tr('Split across budgets and savings goals', 'Auf Budgets und Sparziele verteilen'),
		selectTarget: tr('Select budget or goal', 'Budget oder Ziel auswählen'),
		shareBudget: tr(
			(n: number) => `Budget or goal of share ${n}`,
			(n) => `Budget oder Ziel von Anteil ${n}`
		),
		shareAmount: tr(
			(n: number) => `Amount of share ${n}`,
			(n) => `Betrag von Anteil ${n}`
		),
		restAdd: tr(
			'Add the unassigned rest to this share',
			'Den nicht zugeordneten Rest diesem Anteil hinzufügen'
		),
		restTake: tr('Take the excess out of this share', 'Den Überschuss von diesem Anteil abziehen'),
		rest: tr('Rest', 'Rest'),
		removeShare: tr(
			(n: number) => `Remove share ${n}`,
			(n) => `Anteil ${n} entfernen`
		),
		remove: tr('Remove', 'Entfernen'),
		addShare: tr('Add share', 'Anteil hinzufügen'),
		allAssigned: tr('All assigned', 'Alles zugeordnet'),
		unassigned: tr('Unassigned', 'Nicht zugeordnet'),
		overBy: tr('Over by', 'Zu viel um'),
		earnFailed: tr(
			(name: string, error: string) => `Could not earn "${name}": ${error}`,
			(name, error) => `„${name}“ konnte nicht gebucht werden: ${error}`
		),
		earned: tr(
			(name: string, amount: string, budgets: number, next: string) =>
				`Earned "${name}" (${amount}) into ${budgets} ${plural(budgets, 'budget', 'budgets')}. Next due ${next}.`,
			(name, amount, budgets, next) =>
				`„${name}“ (${amount}) auf ${budgets} ${plural(budgets, 'Budget', 'Budgets')} gebucht. Nächste Fälligkeit: ${next}.`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the income "${name}"?`,
			(name) => `Die Einnahme „${name}“ löschen?`
		),
		sources: tr('Income sources', 'Einnahmequellen'),
		dueSoonTitle: tr(
			(date: string) => `Income due before ${date}, overdue ones included`,
			(date) => `Vor dem ${date} fällige Einnahmen, überfällige eingeschlossen`
		),
		averageTitle: tr(
			'Monthly incomes, plus quarterly ones divided by 3 and yearly ones by 12',
			'Monatliche Einnahmen, dazu vierteljährliche geteilt durch 3 und jährliche durch 12'
		),
		skipTitle: tr(
			'Move to the next due date without a transaction',
			'Ohne Buchung auf die nächste Fälligkeit verschieben'
		),
		earnTitle: tr(
			'Book one transaction per budget and move to the next due date',
			'Je Budget eine Buchung anlegen und auf die nächste Fälligkeit verschieben'
		),
		earnItem: tr(
			(name: string) => `Earn ${name}`,
			(name) => `${name} verbuchen`
		),
		earn: tr('Earn', 'Buchen'),
		none: tr('No incomes yet.', 'Noch keine Einnahmen.'),
		assignFirst: tr(
			'Assign the whole amount to budgets first',
			'Ordne zuerst den ganzen Betrag Budgets zu'
		)
	},
	chart: {
		label: tr(
			'Monthly spending compared to the limit',
			'Monatliche Ausgaben im Vergleich zum Limit'
		),
		spent: tr('Spent', 'Ausgegeben'),
		limit: tr('Limit', 'Limit'),
		overBy: tr('Over by', 'Überschritten um'),
		left: tr(
			(amount: string) => `${amount} left`,
			(amount) => `${amount} übrig`
		),
		caption: tr('Monthly spending', 'Monatliche Ausgaben'),
		month: tr('Month', 'Monat')
	},

	filters: {
		toggle: tr('Filters', 'Filter'),
		label: tr('Filter transactions', 'Buchungen filtern'),
		searchPlaceholder: tr('Search description…', 'Beschreibung durchsuchen …'),
		search: tr('Search description', 'Beschreibung durchsuchen'),
		searchHint: tr(
			"Combine terms with AND, OR and NOT (all capitals), e.g. 'coffee AND NOT starbucks'. Precedence: NOT > AND > OR.",
			"Begriffe mit AND, OR und NOT (in Großbuchstaben) verknüpfen, z. B. 'kaffee AND NOT starbucks'. Vorrang: NOT > AND > OR."
		),
		fromDate: tr('From date', 'Von Datum'),
		from: tr('From', 'Von'),
		untilDate: tr('Until date', 'Bis Datum'),
		until: tr('Until', 'Bis'),
		quickRange: tr('Quick date range', 'Schnellauswahl Zeitraum'),
		range: tr('Range', 'Zeitraum'),
		allBudgets: tr('All budgets', 'Alle Budgets'),
		allAccounts: tr('All wallets', 'Alle Konten'),
		tag: tr('Tag', 'Tag'),
		allTags: tr('All tags', 'Alle Tags'),
		allTypes: tr('All types', 'Alle Arten'),
		clear: tr('Clear', 'Zurücksetzen')
	},

	stocks: {
		neverFetched: tr('never fetched', 'nie abgerufen'),
		asOf: tr(
			(date: string) => `as of ${date}`,
			(date) => `Stand ${date}`
		),
		saveFailed: tr(
			(wkn: string, error: string) => `Could not save ${wkn}: ${error}`,
			(wkn, error) => `${wkn} konnte nicht gespeichert werden: ${error}`
		),
		fetchFailed: tr(
			(wkn: string, error: string) => `Could not fetch a price for ${wkn}: ${error}`,
			(wkn, error) => `Für ${wkn} konnte kein Kurs abgerufen werden: ${error}`
		),
		priceJump: tr(
			(next: string, current: string) =>
				`The fetched price (${next}) differs by more than 10 % from the current one (${current}). Use it anyway?`,
			(next, current) =>
				`Der abgerufene Kurs (${next}) weicht um mehr als 10 % vom aktuellen (${current}) ab. Trotzdem übernehmen?`
		),
		fetched: tr(
			(wkn: string) => `Fetched the current price of ${wkn}.`,
			(wkn) => `Aktueller Kurs von ${wkn} abgerufen.`
		),
		pricePositive: tr(
			'The price must be greater than zero.',
			'Der Kurs muss größer als null sein.'
		),
		priceSet: tr(
			(wkn: string, price: string) => `Set the price of ${wkn} to ${price}.`,
			(wkn, price) => `Kurs von ${wkn} auf ${price} gesetzt.`
		),
		saved: tr(
			(wkn: string) => `Saved ${wkn}.`,
			(wkn) => `${wkn} gespeichert.`
		),
		tickerSavedFetched: tr(
			(ticker: string) => `Saved ticker ${ticker} and fetched its price.`,
			(ticker) => `Ticker ${ticker} gespeichert und Kurs abgerufen.`
		),
		tickerSaved: tr(
			(ticker: string) => `Saved ticker ${ticker}.`,
			(ticker) => `Ticker ${ticker} gespeichert.`
		),
		label: tr(
			(wkn: string) => `Stock ${wkn}`,
			(wkn) => `Wertpapier ${wkn}`
		),
		ticker: tr('Ticker', 'Ticker'),
		perShare: tr('per share', 'je Anteil'),
		fetch: tr('Fetch the current price', 'Aktuellen Kurs abrufen'),
		tickerFirst: tr('Save a ticker first', 'Zuerst einen Ticker speichern'),
		pricePerShare: tr('Price per share (€)', 'Kurs je Anteil (€)'),
		setManually: tr('Set price manually', 'Kurs manuell setzen')
	},
	goals: {
		add: tr('Add savings goal', 'Sparziel hinzufügen'),
		edit: tr('Edit savings goal', 'Sparziel bearbeiten'),
		intro: tr(
			'Money put aside in a goal is no longer in a budget, but it stays on your accounts and in your wealth. Fill a goal on the Transfer page or let an income pay into it.',
			'Geld in einem Sparziel steckt in keinem Budget mehr, bleibt aber auf deinen Konten und zählt zum Vermögen. Befülle Ziele über die Umbuchung oder lass eine Einnahme anteilig hineinfließen.'
		),
		none: tr('No savings goals yet.', 'Noch keine Sparziele.'),
		namePlaceholder: tr('e.g. New bike', 'z. B. Neues Fahrrad'),
		target: tr('Target (€)', 'Zielbetrag (€)'),
		targetDate: tr('Target date', 'Zieldatum'),
		optional: tr('optional', 'optional'),
		color: tr('Color', 'Farbe'),
		startAmount: tr('Starting amount (€)', 'Startbetrag (€)'),
		startFrom: tr('Taken from budget', 'Aus Budget'),
		startHint: tr(
			'Optional: moves this much from a budget into the new goal.',
			'Optional: verschiebt diesen Betrag aus einem Budget in das neue Ziel.'
		),
		startBudgetMissing: tr(
			'Please choose the budget the starting amount comes from.',
			'Bitte wähle das Budget, aus dem der Startbetrag kommt.'
		),
		balanceHint: tr(
			'The saved amount changes through transfers and transactions, not here.',
			'Der gesparte Betrag ändert sich über Umbuchungen und Buchungen, nicht hier.'
		),
		targetPositive: tr(
			'The target must be greater than zero.',
			'Der Zielbetrag muss größer als null sein.'
		),
		saved: tr('Saved', 'Gespart'),
		totalSaved: tr('Saved in goals', 'In Zielen gespart'),
		totalTarget: tr('Sum of targets', 'Summe der Ziele'),
		stillMissing: tr('Still missing', 'Fehlt noch'),
		of: tr(
			(target: string) => `of ${target}`,
			(target) => `von ${target}`
		),
		reached: tr('Goal reached', 'Ziel erreicht'),
		missing: tr(
			(amount: string) => `${amount} to go`,
			(amount) => `noch ${amount}`
		),
		until: tr(
			(date: string) => `by ${date}`,
			(date) => `bis ${date}`
		),
		overdue: tr(
			(date: string) => `was due ${date}`,
			(date) => `war fällig am ${date}`
		),
		perMonthNeeded: tr(
			(amount: string) => `${amount} / month needed`,
			(amount) => `${amount} / Monat nötig`
		),
		progress: tr(
			(name: string, percent: number) => `${name}: ${percent}% saved`,
			(name, percent) => `${name}: ${percent} % gespart`
		),
		fill: tr('Fill', 'Befüllen'),
		transactions: tr('Transactions', 'Buchungen'),
		saveFailed: tr(
			(error: string) => `Could not save the savings goal: ${error}`,
			(error) => `Das Sparziel konnte nicht gespeichert werden: ${error}`
		),
		startFailed: tr(
			(error: string) => `The goal was saved, but the starting amount could not be moved: ${error}`,
			(error) =>
				`Das Ziel wurde gespeichert, der Startbetrag konnte aber nicht umgebucht werden: ${error}`
		),
		deleteConfirm: tr(
			(name: string) => `Delete the savings goal "${name}"?`,
			(name) => `Sparziel „${name}“ löschen?`
		),
		deleteFailed: tr(
			(error: string) => `Could not delete the savings goal: ${error}`,
			(error) => `Das Sparziel konnte nicht gelöscht werden: ${error}`
		),
		cannotDelete: tr(
			'Move the money back to a budget and remove the goal from your incomes first.',
			'Buche zuerst das Geld zurück in ein Budget und entferne das Ziel aus deinen Einnahmen.'
		)
	},

	messages: {
		added: tr(
			(name: string) => `Added "${name}".`,
			(name) => `„${name}“ hinzugefügt.`
		),
		saved: tr(
			(name: string) => `Saved "${name}".`,
			(name) => `„${name}“ gespeichert.`
		),
		deleted: tr(
			(name: string) => `Deleted "${name}".`,
			(name) => `„${name}“ gelöscht.`
		)
	},

	dashboard: {
		shortfall: tr(
			(days: number) => `An account could go negative within the next ${days} days`,
			(days) => `Ein Konto könnte in den nächsten ${days} Tagen ins Minus rutschen`
		),
		shortfallWithoutIncome: tr(
			(days: number) =>
				`If no income arrives, an account could go negative within the next ${days} days`,
			(days) => `Ohne Einnahmen könnte ein Konto in den nächsten ${days} Tagen ins Minus rutschen`
		),
		shortfallLine: tr(
			(name: string, date: string, lowest: string) =>
				`${name}: below zero on ${date}, down to ${lowest}`,
			(name, date, lowest) => `${name}: am ${date} im Minus, bis zu ${lowest}`
		),
		dueUntil: tr(
			(date: string) => `until ${date}, overdue included`,
			(date) => `bis ${date}, überfällige eingeschlossen`
		),
		importFailed: tr('Failed to import test data', 'Die Testdaten konnten nicht importiert werden'),
		wealth: tr('Wealth', 'Vermögen'),
		debtsNet: tr('Debts (net)', 'Schulden (Saldo)'),
		wealthParts: tr('What counts as wealth', 'Was zum Vermögen zählt'),
		cash: tr('Cash', 'Guthaben'),
		cashTitle: tr('All wallets', 'Alle Konten'),
		incoming: tr('Incoming', 'Eingänge'),
		outgoing: tr('Outgoing', 'Ausgänge'),
		nextMonth: tr('next month', 'nächster Monat'),
		incomeDue: tr(
			(until: string) => `Income due ${until}`,
			(until) => `Fällige Einnahmen ${until}`
		),
		billsDue: tr(
			(until: string) => `Bills due ${until}`,
			(until) => `Fällige Fixkosten ${until}`
		),
		details: tr('Details', 'Details'),
		noBudgets: tr('No budgets to show.', 'Keine Budgets vorhanden.'),
		setOneUp: tr('Set one up', 'Lege eins an'),
		viewAll: tr('View all', 'Alle anzeigen'),
		noTransactions: tr('No transactions yet.', 'Noch keine Buchungen.'),
		importTestData: tr('Import test data', 'Testdaten importieren'),
		manage: tr('Manage', 'Verwalten'),
		depotOn: tr(
			(wallet: string) => `Depot on ${wallet}`,
			(wallet) => `Depot auf ${wallet}`
		),
		debtsSubtitle: tr('Net of the open debts', 'Offener Saldo'),
		pensionsSubtitle: tr('Last reported balances', 'Letzte Stände'),
		noAccounts: tr('No accounts yet.', 'Noch keine Konten.'),
		addWallet: tr('Add a wallet', 'Lege ein Konto an'),
		toStart: tr('to start.', 'um loszulegen.'),
		comingUp: tr('Coming up', 'Demnächst'),
		overdue: tr('Overdue', 'Überfällig'),
		overdueLower: tr('overdue', 'überfällig'),
		moreDue: tr(
			(n: number) => `${n} more due this month`,
			(n) => `${n} weitere in diesem Monat fällig`
		),
		nothingDue: tr(
			(date: string) => `Nothing due until ${date}.`,
			(date) => `Bis ${date} ist nichts fällig.`
		)
	},
	transfer: {
		accountsTitle: tr('Between accounts', 'Zwischen Konten'),
		accountsDescription: tr(
			'Books an expense on one account and the matching income on the other.',
			'Bucht eine Ausgabe auf dem einen Konto und die passende Einnahme auf dem anderen.'
		),
		budgetsTitle: tr('Between budgets and savings goals', 'Zwischen Budgets und Sparzielen'),
		budgetsDescription: tr(
			'Shifts balance between budgets and savings goals. The account balances stay the same.',
			'Verschiebt Guthaben zwischen Budgets und Sparzielen. Die Kontostände bleiben gleich.'
		),
		budgetsGroup: tr('Budgets', 'Budgets'),
		goalsGroup: tr('Savings goals', 'Sparziele'),
		account: {
			chooseBoth: tr(
				'Choose the account to move from and the account to move to.',
				'Wähle das Konto, von dem, und das Konto, auf das umgebucht wird.'
			),
			choose: tr('Choose account', 'Konto wählen'),
			noneChosen: tr('No account chosen', 'Kein Konto gewählt'),
			needTwo: tr(
				'You need at least two accounts to move money between them.',
				'Zum Umbuchen brauchst du mindestens zwei Konten.'
			)
		},
		budget: {
			chooseBoth: tr(
				'Choose where to move from and where to move to.',
				'Wähle, von wo und wohin umgebucht wird.'
			),
			choose: tr('Choose budget or goal', 'Budget oder Ziel wählen'),
			noneChosen: tr('Nothing chosen', 'Nichts gewählt'),
			needTwo: tr(
				'You need at least two budgets or savings goals to move money between them.',
				'Zum Umbuchen brauchst du mindestens zwei Budgets oder Sparziele.'
			)
		},
		failed: tr(
			(error: string) => `Could not move the money: ${error}`,
			(error) => `Das Geld konnte nicht umgebucht werden: ${error}`
		),
		moved: tr(
			(amount: string, from: string, to: string) => `Moved ${amount} from "${from}" to "${to}".`,
			(amount, from, to) => `${amount} von „${from}“ nach „${to}“ umgebucht.`
		),
		after: tr('after the transfer', 'nach der Umbuchung'),
		from: tr('From', 'Von'),
		to: tr('To', 'Nach'),
		swap: tr('Swap direction', 'Richtung tauschen'),
		submit: tr('Move money', 'Geld umbuchen')
	},

	depot: {
		projectionExplanation: tr(
			(year: number, plan: string) =>
				`Today's value until 1 January ${year}: each year the monthly contributions are added and then the value grows once by the expected rate (${plan}). Set both on the Accounts page.`,
			(year, plan) =>
				`Heutiger Wert bis zum 1. Januar ${year}: Jedes Jahr werden die monatlichen Beiträge addiert, dann wächst der Wert einmal um die erwartete Rate (${plan}). Beides wird auf der Seite Konten festgelegt.`
		),
		stockNotFound: tr(
			(wkn: string) => `Could not find ${wkn} to save its ticker.`,
			(wkn) => `${wkn} wurde nicht gefunden, der Ticker konnte nicht gespeichert werden.`
		),
		tickerNotSaved: tr(
			(error: string) => `The trade is saved, but not the ticker: ${error}`,
			(error) => `Der Trade ist gespeichert, aber nicht der Ticker: ${error}`
		),
		priceNotFetched: tr(
			(ticker: string) => `Saved ticker ${ticker}, but could not fetch its price yet.`,
			(ticker) => `Ticker ${ticker} gespeichert, aber der Kurs konnte noch nicht abgerufen werden.`
		),
		lotOf: tr(
			(remaining: number, quantity: number) => `${remaining} of ${quantity}`,
			(remaining, quantity) => `${remaining} von ${quantity}`
		),
		quantityTotalRequired: tr(
			'Quantity and total are required.',
			'Anzahl und Gesamtbetrag sind erforderlich.'
		),
		saveFailed: tr('Could not save the trade.', 'Der Trade konnte nicht gespeichert werden.'),
		deleteConfirm: tr(
			'Delete this trade? Its wallet transaction is removed as well.',
			'Diesen Trade löschen? Die zugehörige Kontobuchung wird ebenfalls entfernt.'
		),
		deleteFailed: tr('Could not delete the trade.', 'Der Trade konnte nicht gelöscht werden.'),
		settledVia: tr(
			(wallet: string) => `settled via ${wallet}`,
			(wallet) => `abgerechnet über ${wallet}`
		),
		budget: tr(
			(budget: string) => `budget ${budget}`,
			(budget) => `Budget ${budget}`
		),
		invested: tr('Invested', 'Investiert'),
		realized: tr('Realized', 'Realisiert'),
		newTrade: tr('New trade', 'Neuer Trade'),
		buy: tr('Buy', 'Kauf'),
		sell: tr('Sell', 'Verkauf'),
		shares: tr(
			(n: number) => `${n} ${plural(n, 'share', 'shares')}`,
			(n) => `${n} Stück`
		),
		newPosition: tr(
			(wkn: string) => `New position: ${wkn}`,
			(wkn) => `Neue Position: ${wkn}`
		),
		newStockTitle: tr(
			'New stock: its ticker fetches the current price',
			'Neues Wertpapier: über den Ticker wird der aktuelle Kurs abgerufen'
		),
		quantity: tr('Quantity', 'Anzahl'),
		totalEur: tr('Total (€)', 'Gesamt (€)'),
		positions: tr('Positions', 'Positionen'),
		positionCount: tr(
			(n: number) => `${n} ${plural(n, 'position', 'positions')}`,
			(n) => `${n} ${plural(n, 'Position', 'Positionen')}`
		),
		positionTitle: tr(
			'Click a position to show its lots, oldest first - the order a sale consumes them',
			'Klicke auf eine Position, um ihre Tranchen zu sehen, älteste zuerst – in dieser Reihenfolge werden sie verkauft'
		),
		position: tr('Position', 'Position'),
		avgPrice: tr('Avg. price', 'Ø Kurs'),
		value: tr('Value', 'Wert'),
		editTicker: tr('Edit ticker and price', 'Ticker und Kurs bearbeiten'),
		addTickerTitle: tr(
			'Add a ticker to fetch the current price',
			'Ticker hinzufügen, um den aktuellen Kurs abzurufen'
		),
		addTicker: tr('Add ticker', 'Ticker hinzufügen'),
		paidTax: tr('Paid tax', 'Gez. Steuer'),
		paidTaxTitle: tr(
			'Tax already paid on this position before selling (Vorabpauschale).',
			'Bereits vor dem Verkauf gezahlte Steuer auf diese Position (Vorabpauschale).'
		),
		addTax: tr('Add', 'Erfassen'),
		addPaidTax: tr(
			(wkn: string) => `Add paid tax for ${wkn}`,
			(wkn) => `Gezahlte Steuer für ${wkn} erfassen`
		),
		taxEstimate: tr('Tax est.', 'Steuer ca.'),
		taxEstimateExplanation: tr(
			(rate: string, onFullValue: boolean) =>
				`What selling today would cost in tax: ${rate} of the ${onFullValue ? 'whole value' : 'gain'}, minus the tax already paid (Vorabpauschale). The rate is set on the depot. The saver's allowance and church tax are not considered.`,
			(rate, onFullValue) =>
				`Was ein Verkauf heute an Steuer kosten würde: ${rate} ${onFullValue ? 'des gesamten Werts' : 'des Gewinns'}, abzüglich der bereits gezahlten Steuer (Vorabpauschale). Der Satz ist im Depot hinterlegt. Sparerpauschbetrag und Kirchensteuer sind nicht berücksichtigt.`
		),
		prepaidTaxTitle: tr(
			(wkn: string) => `Paid tax · ${wkn}`,
			(wkn) => `Gezahlte Steuer · ${wkn}`
		),
		prepaidTaxIntro: tr(
			'Tax paid on this position before selling it, such as the yearly Vorabpauschale. It is offset against the tax estimate.',
			'Vor dem Verkauf auf diese Position gezahlte Steuer, etwa die jährliche Vorabpauschale. Sie wird mit der Steuerschätzung verrechnet.'
		),
		paidSoFar: tr('Paid so far', 'Bisher gezahlt'),
		additionalTax: tr('Additional tax (€)', 'Zusätzliche Steuer (€)'),
		additional: tr('Additional', 'Zusätzlich'),
		newPaidTotal: tr('New total', 'Neue Summe'),
		bookedOn: tr(
			(wallet: string, budget: string) => `Booked as an expense on ${wallet}, budget ${budget}.`,
			(wallet, budget) => `Wird als Ausgabe auf ${wallet} gebucht, Budget ${budget}.`
		),
		partlyUsedBySells: tr(
			'Sells have used up the share of the payments that belonged to the shares sold.',
			'Verkäufe haben den Anteil der Zahlungen verbraucht, der auf die verkauften Anteile entfiel.'
		),
		paymentHistory: tr('Payments', 'Zahlungen'),
		taxAmountInvalid: tr(
			'Enter an amount greater than zero.',
			'Gib einen Betrag größer als null ein.'
		),
		taxSaveFailed: tr(
			(error: string) => `Could not save the payment: ${error}`,
			(error) => `Die Zahlung konnte nicht gespeichert werden: ${error}`
		),
		taxDeleteConfirm: tr(
			'Delete this payment? Its expense is removed from the wallet as well.',
			'Diese Zahlung löschen? Die zugehörige Ausgabe wird ebenfalls vom Konto entfernt.'
		),
		taxDeleteFailed: tr(
			(error: string) => `Could not delete the payment: ${error}`,
			(error) => `Die Zahlung konnte nicht gelöscht werden: ${error}`
		),
		deletePayment: tr(
			(date: string) => `Delete payment of ${date}`,
			(date) => `Zahlung vom ${date} löschen`
		),
		split: tr('Split', 'Split'),
		bookSplit: tr(
			(wkn: string) => `Book a stock split of ${wkn}`,
			(wkn) => `Aktiensplit von ${wkn} erfassen`
		),
		splitTitle: tr(
			(wkn: string) => `Stock split · ${wkn}`,
			(wkn) => `Aktiensplit · ${wkn}`
		),
		splitIntro: tr(
			'Converts the shares this depot held before that day. What was invested stays the same, and no money is moved.',
			'Rechnet die Anteile um, die vor diesem Tag im Depot lagen. Der investierte Betrag bleibt gleich, und es wird kein Geld gebucht.'
		),
		sharesBefore: tr('Old shares', 'Alte Anteile'),
		sharesAfter: tr('New shares', 'Neue Anteile'),
		splitRatioHint: tr(
			'1 to 10 turns each share into ten, 10 to 1 merges ten into one.',
			'1 zu 10 macht aus jedem Anteil zehn, 10 zu 1 legt zehn zu einem zusammen.'
		),
		splitRatio: tr(
			(before: string, after: string) => `${before} to ${after}`,
			(before, after) => `${before} zu ${after}`
		),
		splitRatioInvalid: tr(
			'Both numbers must be greater than zero and not the same.',
			'Beide Zahlen müssen größer als null und verschieden sein.'
		),
		splitPreviewUnknown: tr(
			'There are trades on or after this day. They already count in new shares and are not converted.',
			'Es gibt Trades an oder nach diesem Tag. Sie zählen bereits in neuen Anteilen und werden nicht umgerechnet.'
		),
		convertPrice: tr(
			(from: string, to: string) => `Convert the price as well: ${from} → ${to}`,
			(from, to) => `Kurs ebenfalls umrechnen: ${from} → ${to}`
		),
		priceFetchedAfterSplit: tr(
			'The current price is fetched after saving.',
			'Nach dem Speichern wird der aktuelle Kurs abgerufen.'
		),
		splitSaved: tr(
			(wkn: string, price: string) => `Split of ${wkn} saved. Price per share: ${price}.`,
			(wkn, price) => `Split von ${wkn} gespeichert. Kurs pro Anteil: ${price}.`
		),
		splitSavedCheckPrice: tr(
			(wkn: string, price: string) =>
				`Split of ${wkn} saved, but its price is still ${price}. Check it under the ticker.`,
			(wkn, price) =>
				`Split von ${wkn} gespeichert, aber der Kurs steht noch bei ${price}. Bitte beim Ticker prüfen.`
		),
		splitSaveFailed: tr(
			(error: string) => `Could not save the split: ${error}`,
			(error) => `Der Split konnte nicht gespeichert werden: ${error}`
		),
		splitHistory: tr('Booked splits', 'Erfasste Splits'),
		deleteSplit: tr(
			(date: string) => `Delete split of ${date}`,
			(date) => `Split vom ${date} löschen`
		),
		splitDeleteConfirm: tr(
			'Delete this split? The shares are converted back; the price stays as it is.',
			'Diesen Split löschen? Die Anteile werden zurückgerechnet, der Kurs bleibt unverändert.'
		),
		splitDeleteFailed: tr(
			(error: string) => `Could not delete the split: ${error}`,
			(error) => `Der Split konnte nicht gelöscht werden: ${error}`
		),
		splitCannotDelete: tr(
			'Shares from this split have already been sold',
			'Anteile aus diesem Split wurden bereits verkauft'
		),
		noPositions: tr(
			'No shares held in this depot.',
			'In diesem Depot werden keine Anteile gehalten.'
		),
		trades: tr('Trades', 'Trades'),
		tradeCount: tr(
			(n: number) => `${n} ${plural(n, 'trade', 'trades')}`,
			(n) => `${n} ${plural(n, 'Trade', 'Trades')}`
		),
		filterType: tr('Filter by type', 'Nach Art filtern'),
		filterWkn: tr('Filter by WKN', 'Nach WKN filtern'),
		allWkns: tr('All WKNs', 'Alle WKNs'),
		deleteBuy: tr(
			(wkn: string) => `Delete buy of ${wkn}`,
			(wkn) => `Kauf von ${wkn} löschen`
		),
		deleteSell: tr(
			(wkn: string) => `Delete sell of ${wkn}`,
			(wkn) => `Verkauf von ${wkn} löschen`
		),
		cannotDelete: tr(
			'Shares from this buy have already been sold',
			'Anteile aus diesem Kauf wurden bereits verkauft'
		),
		noMatch: tr('No trades match these filters.', 'Keine Trades passen zu diesen Filtern.'),
		none: tr('No trades yet.', 'Noch keine Trades.')
	},

	scenarios: {
		intro: tr(
			'Play through what would happen if. Your real data is only the starting point: nothing here is saved, and everything is gone when you leave the page.',
			'Spiel durch, was wäre, wenn. Deine echten Daten sind nur der Ausgangspunkt: Hier wird nichts gespeichert, und beim Verlassen der Seite ist alles wieder weg.'
		),
		current: tr('As things are', 'Wie bisher'),
		changed: tr('What if', 'Was wäre wenn'),
		difference: tr('Difference', 'Unterschied'),
		wealth: tr('Wealth over time', 'Vermögen im Zeitverlauf'),
		chartLabel: tr(
			'Expected wealth, as things are and with your changes',
			'Erwartetes Vermögen, wie bisher und mit deinen Änderungen'
		),
		chartDate: tr('Date on the chart', 'Datum im Diagramm'),
		counted: tr('Counted:', 'Mitgezählt:'),
		failed: tr(
			(error: string) => `Could not calculate the scenario: ${error}`,
			(error) => `Das Szenario konnte nicht berechnet werden: ${error}`
		),
		belowZero: tr(
			(date: string, lowest: string) =>
				`With these changes your accounts would go into the red: down to ${lowest} on ${date}.`,
			(date, lowest) =>
				`Mit diesen Änderungen rutschen deine Konten ins Minus: bis auf ${lowest} am ${date}.`
		),

		result: tr('Where it leads', 'Wohin es führt'),
		wealthOn: tr(
			(date: string) => `Wealth on ${date}`,
			(date) => `Vermögen am ${date}`
		),
		leftOver: tr('Left over per month', 'Monatlich übrig'),
		leftOverNote: tr(
			(date: string) =>
				`Income minus bills, loan payments, everyday spending and savings plans; average of the year from ${date}`,
			(date) =>
				`Einnahmen minus Fixkosten, Kreditraten, Alltagsausgaben und Sparpläne; Durchschnitt des Jahres ab ${date}`
		),
		lowest: tr('Lowest balance', 'Niedrigster Kontostand'),
		lowestNote: tr('All accounts together', 'Alle Konten zusammen'),
		on: tr(
			(date: string) => `on ${date}`,
			(date) => `am ${date}`
		),
		retirementIncome: tr('Monthly income at retirement', 'Monatliche Rente'),
		from: tr(
			(year: number) => `from ${year}`,
			(year) => `ab ${year}`
		),
		reached: tr('Reached', 'Erreicht'),
		notReached: tr('Not before retirement', 'Nicht vor der Rente'),
		payoff: tr(
			(loan: string) => `${loan} paid off`,
			(loan) => `${loan} abbezahlt`
		),
		interest: tr(
			(loan: string) => `${loan}: interest until then`,
			(loan) => `${loan}: Zinsen bis dahin`
		),
		never: tr('No end in sight', 'Kein Ende in Sicht'),

		changes: tr('Your changes', 'Deine Änderungen'),
		addChange: tr('Add change', 'Änderung hinzufügen'),
		editChange: tr('Edit change', 'Änderung bearbeiten'),
		noChanges: tr(
			'Nothing changed yet. Add a change, such as a raise, a higher savings rate or an extra repayment, and see where it leads.',
			'Noch nichts geändert. Füge eine Änderung hinzu, etwa eine Gehaltserhöhung, eine höhere Sparrate oder eine Sondertilgung, und sieh dir an, wohin sie führt.'
		),
		include: tr(
			(change: string) => `Include: ${change}`,
			(change) => `Berücksichtigen: ${change}`
		),
		reset: tr('Start over', 'Zurücksetzen'),

		assumptions: tr('Assumptions', 'Annahmen'),
		everyday: tr('Everyday spending per month (EUR)', 'Alltagsausgaben pro Monat (EUR)'),
		everydayBreakdown: tr(
			(months: number, expenses: string, bills: string, loans: string) =>
				`Estimated from the last ${months} ${plural(months, 'month', 'months')}: ${expenses} of expenses per month, minus ${bills} of bills and ${loans} of loan payments. Applies to both versions.`,
			(months, expenses, bills, loans) =>
				`Geschätzt aus ${plural(months, 'dem letzten Monat', `den letzten ${months} Monaten`)}: ${expenses} Ausgaben pro Monat, minus ${bills} Fixkosten und ${loans} Kreditraten. Gilt für beide Verläufe.`
		),
		everydayUnknown: tr(
			'There are no expenses from past months to estimate this from. Applies to both versions.',
			'Es gibt keine Ausgaben aus vergangenen Monaten, um das zu schätzen. Gilt für beide Verläufe.'
		),
		retirementYear: tr('What if I retire in', 'Was, wenn ich in Rente gehe im Jahr'),
		targetIncome: tr(
			'What if I need per month then (EUR)',
			'Was, wenn ich dann pro Monat brauche (EUR)'
		),
		baristaIncome: tr(
			'What if an easier job pays per month (EUR)',
			'Was, wenn ein leichterer Job pro Monat bringt (EUR)'
		),
		baristaHint: tr('For Barista FIRE only', 'Nur für Barista FIRE'),
		notes: tr(
			'Money on accounts earns no interest. Depots and pensions grow as entered on the Accounts and Pensions pages, savings plans of depots are paid from the accounts, and pension contributions only when you change them here. Loans go on at the same terms after their due date. Taxes and inflation are not included.',
			'Geld auf Konten bringt keine Zinsen. Depots und Altersvorsorge wachsen wie auf den Seiten Konten und Altersvorsorge eingetragen. Sparpläne der Depots gehen von den Konten ab, Beiträge zur Altersvorsorge nur, wenn du sie hier änderst. Kredite laufen nach ihrer Fälligkeit zu gleichen Konditionen weiter. Steuern und Inflation sind nicht enthalten.'
		),

		kind: tr('What changes?', 'Was ändert sich?'),
		types: {
			MONTHLY: tr('Monthly income or spending', 'Monatliche Einnahme oder Ausgabe'),
			ONE_OFF: tr('One-off income or spending', 'Einmalige Einnahme oder Ausgabe'),
			SAVINGS_RATE: tr('Savings rate', 'Sparrate'),
			TRANSFER: tr('Invest or withdraw once', 'Einmalig anlegen oder entnehmen'),
			GROWTH: tr('Expected growth', 'Erwartete Rendite'),
			CRASH: tr('Market crash', 'Börsencrash'),
			LOAN_EXTRA: tr('Extra loan repayment', 'Sondertilgung'),
			LOAN_MONTHLY: tr('Higher loan payment', 'Höhere Kreditrate'),
			NEW_LOAN: tr('New loan', 'Neuer Kredit')
		},
		direction: tr('Direction', 'Richtung'),
		moreMoney: tr('More money (income, saved cost)', 'Mehr Geld (Einnahme, gesparte Kosten)'),
		lessMoney: tr(
			'Less money (spending, lost income)',
			'Weniger Geld (Ausgabe, weniger Einnahmen)'
		),
		invest: tr('Account → investment', 'Konto → Anlage'),
		withdraw: tr('Investment → account', 'Anlage → Konto'),
		keepsValue: tr(
			'Keeps its value (counts as an asset, e.g. a house)',
			'Behält seinen Wert (zählt als Sachwert, z. B. ein Haus)'
		),
		target: tr('Depot or pension', 'Depot oder Altersvorsorge'),
		depot: tr('Depot', 'Depot'),
		loan: tr('Loan', 'Kredit'),
		allSavings: tr('All depots and pensions', 'Alle Depots und Altersvorsorgen'),
		allDepots: tr('All depots', 'Alle Depots'),
		newRate: tr('New monthly savings rate (EUR)', 'Neue monatliche Sparrate (EUR)'),
		newGrowth: tr('New growth per year (%)', 'Neue Rendite pro Jahr (%)'),
		loss: tr('Loss (%)', 'Verlust (%)'),
		extraPerMonth: tr('Additional per month (EUR)', 'Zusätzlich pro Monat (EUR)'),
		borrowed: tr('Loan amount (EUR)', 'Kreditbetrag (EUR)'),
		interestRate: tr('Interest per year (%)', 'Zinsen pro Jahr (%)'),
		installment: tr('Monthly payment (EUR)', 'Monatliche Rate (EUR)'),
		installmentTooLow: tr(
			(interest: string) =>
				`The monthly payment must be higher than the first interest, ${interest}.`,
			(interest) => `Die Rate muss höher sein als die ersten Zinsen, ${interest}.`
		),
		start: tr('From', 'Ab'),
		until: tr('Until', 'Bis'),
		untilBeforeStart: tr(
			'The end cannot be before the start.',
			'Das Ende darf nicht vor dem Beginn liegen.'
		),
		label: tr('Name', 'Bezeichnung'),
		labelHint: tr('e.g. part-time job', 'z. B. Teilzeit'),
		perMonth: tr(
			(amount: string) => `${amount} per month`,
			(amount) => `${amount} pro Monat`
		),
		perYear: tr(
			(rate: string) => `${rate} per year`,
			(rate) => `${rate} pro Jahr`
		),
		newLoanTerms: tr(
			(amount: string, rate: string, installment: string) =>
				`${amount} at ${rate}, ${installment} per month`,
			(amount, rate, installment) => `${amount} zu ${rate}, ${installment} pro Monat`
		),
		fromDay: tr(
			(date: string) => `from ${date}`,
			(date) => `ab ${date}`
		),
		fromUntil: tr(
			(from: string, until: string) => `${from} to ${until}`,
			(from, until) => `${from} bis ${until}`
		)
	}

	// @sections
};

/** The labels of one language: the tree with each tr(en, de) replaced by one variant. */
type Resolve<T> =
	T extends Tr<infer V>
		? V
		: T extends Record<string, unknown>
			? { [K in keyof T]: Resolve<T[K]> }
			: T;

export type Translations = Resolve<typeof tree>;

function resolve(node: unknown, lang: 'en' | 'de'): unknown {
	if (node instanceof Tr) return node[lang];
	return Object.fromEntries(
		Object.entries(node as Record<string, unknown>).map(([k, v]) => [k, resolve(v, lang)])
	);
}

export const translations = {
	en: resolve(tree, 'en') as Translations,
	de: resolve(tree, 'de') as Translations
};
