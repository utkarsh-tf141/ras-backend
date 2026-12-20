package mail

func GenerateMail(to, subject, body string) Mail {
	return GenerateMailFrom("unspecified", to, subject, body)
}

func GenerateMailFrom(source, to, subject, body string) Mail {
	return Mail{
		To:      []string{to},
		Subject: subject,
		Body:    body,
		Source:  source,
	}
}

func GenerateMails(to []string, subject, body string) Mail {
	return GenerateMailsFrom("unspecified", to, subject, body)
}

func GenerateMailsFrom(source string, to []string, subject, body string) Mail {
	return Mail{
		To:      to,
		Subject: subject,
		Body:    body,
		Source:  source,
	}
}
