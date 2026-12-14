package software

// filters.go is what the shelf's two filters decide on their own: which platforms the
// picker may offer, which download figure the head quotes, and which reason an empty page
// gives. All of it is read off what the service answered, because a page that offered a
// platform the picked application does not ship, or kept quoting a figure that covers the
// releases it has just hidden, would be inventing the one thing this package promises not
// to invent.
//
// The filters are set in shelf.go - nothing here changes them.

// allFilter is the picker's "no filter" choice. It is a value rather than the
// empty string because pickers drop an option with nothing to say and rewrite a
// bound value that has no words - so an unset filter has to be a word of its own.
// filterCode turns it back into nothing before the service is asked.
const allFilter = "*"

// targets is the platform list the filter offers for the picked application. It is
// read off what the service answered, so the shelf can never offer a filter for a
// platform it does not ship the picked application for.
//
// The current choice is kept in the list even when the service no longer reports
// it: the picker is given a bound value it must contain, and silently widening or
// resetting the filter here would make the answer come back for a question the
// operator did not ask.
func (sw *Shelf) targets() []string {
	list := append([]string{allFilter}, TargetsFor(sw.apps, filterCode(sw.app))...)
	if !contains(list, sw.target) {
		list = append(list, sw.target)
	}
	return list
}

// downloads is the figure the shelf's head carries: the selected application's own
// total, and the platform's total only while the column reads "all applications",
// so the number never claims to be about a narrower set of releases than it is.
//
// A platform filter moves it too - the service publishes one figure per
// application-platform pair, and a page that has hidden every other platform
// cannot keep quoting the number that covers them. An application the list does
// not carry reports nothing rather than the site total, because inventing a figure
// is the one thing this page must not do.
func (sw *Shelf) downloads() int64 {
	code := filterCode(sw.app)
	if code == "" {
		return sw.siteTotal
	}
	target := filterCode(sw.target)
	for _, one := range sw.apps {
		if one.Name != code {
			continue
		}
		if target != "" {
			if n, ok := one.TargetTotals[target]; ok {
				return n
			}
		}
		return one.DownloadTotal
	}
	return 0
}

// emptyWords is why the page is empty, in as many words as the shelf knows. The
// two cases read the same on screen and are not the same thing: nothing published
// is the service's answer, while a filtered shelf with nothing under it is this
// page's own doing and says which filter to loosen.
func (sw *Shelf) emptyWords() string {
	if filterCode(sw.app) != "" || filterCode(sw.target) != "" {
		return sw.w.EmptyFilter
	}
	return sw.w.EmptyNone
}

// filterCode is a filter choice as the service wants it: allFilter means "ask for
// everything", which the service reads as an omitted query value.
func filterCode(v string) string {
	if v == allFilter {
		return ""
	}
	return v
}

// contains is membership for the handful of strings a filter list holds.
func contains(list []string, want string) bool {
	for _, one := range list {
		if one == want {
			return true
		}
	}
	return false
}
