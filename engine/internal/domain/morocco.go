package domain

import "strings"

type moroccanCitySpec struct {
	canonical string
	region    string
}

var cityLookup = map[string]moroccanCitySpec{
	"casablanca":     {canonical: "Casablanca", region: "Casablanca-Settat"},
	"الدار البيضاء":  {canonical: "Casablanca", region: "Casablanca-Settat"},
	"casa":           {canonical: "Casablanca", region: "Casablanca-Settat"},
	"mohammedia":     {canonical: "Mohammedia", region: "Casablanca-Settat"},
	"el jadida":      {canonical: "El Jadida", region: "Casablanca-Settat"},
	"settat":         {canonical: "Settat", region: "Casablanca-Settat"},
	"berrechid":      {canonical: "Berrechid", region: "Casablanca-Settat"},
	"benslimane":     {canonical: "Benslimane", region: "Casablanca-Settat"},
	"rabat":          {canonical: "Rabat", region: "Rabat-Salé-Kénitra"},
	"الرباط":         {canonical: "Rabat", region: "Rabat-Salé-Kénitra"},
	"salé":           {canonical: "Salé", region: "Rabat-Salé-Kénitra"},
	"sale":           {canonical: "Salé", region: "Rabat-Salé-Kénitra"},
	"سلا":            {canonical: "Salé", region: "Rabat-Salé-Kénitra"},
	"kénitra":        {canonical: "Kénitra", region: "Rabat-Salé-Kénitra"},
	"kenitra":        {canonical: "Kénitra", region: "Rabat-Salé-Kénitra"},
	"القنيطرة":       {canonical: "Kénitra", region: "Rabat-Salé-Kénitra"},
	"témara":         {canonical: "Témara", region: "Rabat-Salé-Kénitra"},
	"temara":         {canonical: "Témara", region: "Rabat-Salé-Kénitra"},
	"tanger":         {canonical: "Tanger", region: "Tanger-Tétouan-Al Hoceïma"},
	"tangier":        {canonical: "Tanger", region: "Tanger-Tétouan-Al Hoceïma"},
	"طنجة":           {canonical: "Tanger", region: "Tanger-Tétouan-Al Hoceïma"},
	"tétouan":        {canonical: "Tétouan", region: "Tanger-Tétouan-Al Hoceïma"},
	"tetouan":        {canonical: "Tétouan", region: "Tanger-Tétouan-Al Hoceïma"},
	"تطوان":          {canonical: "Tétouan", region: "Tanger-Tétouan-Al Hoceïma"},
	"al hoceima":     {canonical: "Al Hoceïma", region: "Tanger-Tétouan-Al Hoceïma"},
	"al hoceïma":     {canonical: "Al Hoceïma", region: "Tanger-Tétouan-Al Hoceïma"},
	"larache":        {canonical: "Larache", region: "Tanger-Tétouan-Al Hoceïma"},
	"fès":            {canonical: "Fès", region: "Fès-Meknès"},
	"fes":            {canonical: "Fès", region: "Fès-Meknès"},
	"فاس":            {canonical: "Fès", region: "Fès-Meknès"},
	"meknès":         {canonical: "Meknès", region: "Fès-Meknès"},
	"meknes":         {canonical: "Meknès", region: "Fès-Meknès"},
	"مكناس":          {canonical: "Meknès", region: "Fès-Meknès"},
	"taza":           {canonical: "Taza", region: "Fès-Meknès"},
	"ifrane":         {canonical: "Ifrane", region: "Fès-Meknès"},
	"marrakech":      {canonical: "Marrakech", region: "Marrakech-Safi"},
	"marrakesh":      {canonical: "Marrakech", region: "Marrakech-Safi"},
	"مراكش":          {canonical: "Marrakech", region: "Marrakech-Safi"},
	"safi":           {canonical: "Safi", region: "Marrakech-Safi"},
	"essaouira":      {canonical: "Essaouira", region: "Marrakech-Safi"},
	"agadir":         {canonical: "Agadir", region: "Souss-Massa"},
	"أكادير":         {canonical: "Agadir", region: "Souss-Massa"},
	"inezgane":       {canonical: "Inezgane", region: "Souss-Massa"},
	"taroudant":      {canonical: "Taroudant", region: "Souss-Massa"},
	"tiznit":         {canonical: "Tiznit", region: "Souss-Massa"},
	"oujda":          {canonical: "Oujda", region: "Oriental"},
	"وجدة":           {canonical: "Oujda", region: "Oriental"},
	"nador":          {canonical: "Nador", region: "Oriental"},
	"الناظور":        {canonical: "Nador", region: "Oriental"},
	"berkane":        {canonical: "Berkane", region: "Oriental"},
	"béni mellal":    {canonical: "Béni Mellal", region: "Béni Mellal-Khénifra"},
	"beni mellal":    {canonical: "Béni Mellal", region: "Béni Mellal-Khénifra"},
	"بني ملال":       {canonical: "Béni Mellal", region: "Béni Mellal-Khénifra"},
	"khouribga":      {canonical: "Khouribga", region: "Béni Mellal-Khénifra"},
	"khénifra":       {canonical: "Khénifra", region: "Béni Mellal-Khénifra"},
	"khenifra":       {canonical: "Khénifra", region: "Béni Mellal-Khénifra"},
	"errachidia":     {canonical: "Errachidia", region: "Drâa-Tafilalet"},
	"ouarzazate":     {canonical: "Ouarzazate", region: "Drâa-Tafilalet"},
	"tinghir":        {canonical: "Tinghir", region: "Drâa-Tafilalet"},
	"zagora":         {canonical: "Zagora", region: "Drâa-Tafilalet"},
	"guelmim":        {canonical: "Guelmim", region: "Guelmim-Oued Noun"},
	"tan-tan":        {canonical: "Tan-Tan", region: "Guelmim-Oued Noun"},
	"laâyoune":       {canonical: "Laâyoune", region: "Laâyoune-Sakia El Hamra"},
	"laayoune":       {canonical: "Laâyoune", region: "Laâyoune-Sakia El Hamra"},
	"العيون":         {canonical: "Laâyoune", region: "Laâyoune-Sakia El Hamra"},
	"dakhla":         {canonical: "Dakhla", region: "Dakhla-Oued Ed-Dahab"},
	"الداخلة":        {canonical: "Dakhla", region: "Dakhla-Oued Ed-Dahab"},
}

var canonicalRegions = map[string]string{
	"casablanca-settat":         "Casablanca-Settat",
	"rabat-salé-kénitra":        "Rabat-Salé-Kénitra",
	"rabat-sale-kenitra":        "Rabat-Salé-Kénitra",
	"tanger-tétouan-al hoceïma": "Tanger-Tétouan-Al Hoceïma",
	"tanger-tetouan-al hoceima": "Tanger-Tétouan-Al Hoceïma",
	"fès-meknès":                "Fès-Meknès",
	"fes-meknes":                "Fès-Meknès",
	"marrakech-safi":            "Marrakech-Safi",
	"souss-massa":               "Souss-Massa",
	"oriental":                  "Oriental",
	"béni mellal-khénifra":      "Béni Mellal-Khénifra",
	"beni mellal-khenifra":      "Béni Mellal-Khénifra",
	"drâa-tafilalet":            "Drâa-Tafilalet",
	"draa-tafilalet":            "Drâa-Tafilalet",
	"guelmim-oued noun":         "Guelmim-Oued Noun",
	"laâyoune-sakia el hamra":   "Laâyoune-Sakia El Hamra",
	"laayoune-sakia el hamra":   "Laâyoune-Sakia El Hamra",
	"dakhla-oued ed-dahab":      "Dakhla-Oued Ed-Dahab",
}

func NormalizeCity(value string) (city string, region string, ok bool) {
	key := strings.ToLower(strings.TrimSpace(value))
	if spec, found := cityLookup[key]; found {
		return spec.canonical, spec.region, true
	}
	return strings.TrimSpace(value), "", false
}

func NormalizeRegion(value string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(value))
	if region, found := canonicalRegions[key]; found {
		return region, true
	}
	return "", false
}

// InferOccupation derives a normalized occupation from a sanitized title when not explicitly given.
func InferOccupation(title string) (string, bool) {
	lower := strings.ToLower(title)
	rules := []struct {
		match      []string
		occupation string
	}{
		{[]string{"data analyst", "analyste de données", "analyste données"}, "Data analyst"},
		{[]string{"data engineer", "ingénieur données", "ingénieur data"}, "Data engineer"},
		{[]string{"software engineer", "développeur", "developer", "ingénieur logiciel", "مطور برمجيات"}, "Software developer"},
		{[]string{"maintenance", "صيانة"}, "Maintenance engineer"},
		{[]string{"logistics", "logistique"}, "Logistics coordinator"},
		{[]string{"infirmièr", "nurse", "ممرض"}, "Nurse"},
		{[]string{"solaire", "solar technician"}, "Solar technician"},
		{[]string{"customer support", "support client"}, "Customer support specialist"},
		{[]string{"تسويق", "marketing"}, "Marketing specialist"},
		{[]string{"achats", "procurement"}, "Procurement manager"},
		{[]string{"conducteur de travaux", "site supervisor"}, "Site supervisor"},
		{[]string{"financial controller", "contrôleur financier"}, "Financial controller"},
		{[]string{"stagiaire qualité", "quality intern"}, "Quality intern"},
		{[]string{"accountant", "comptable"}, "Accountant"},
		{[]string{"project manager", "chef de projet"}, "Project manager"},
		{[]string{"commercial", "sales", "vente"}, "Sales representative"},
		{[]string{"hr ", "rh", "ressources humaines", "recrutement"}, "Human resources specialist"},
	}
	for _, r := range rules {
		for _, needle := range r.match {
			if strings.Contains(lower, needle) {
				return r.occupation, true
			}
		}
	}
	return "", false
}
