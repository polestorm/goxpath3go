package xpath3

// NamespaceXS is the namespace of the built-in types (xs:integer).
const NamespaceXS = "http://www.w3.org/2001/XMLSchema"

// Type is a built-in atomic type of XML Schema as XPath 3.1 uses it (XDM 3.1, section 2.7.3), or one of the
// built-in types that are not atomic and appear only as type annotations and in sequence types.
type Type uint8

// The built-in types. The order is not part of the contract.
const (
	TypeInvalid Type = iota
	TypeAnyAtomic
	TypeUntypedAtomic
	TypeString
	TypeNormalizedString
	TypeToken
	TypeLanguage
	TypeNMTOKEN
	TypeName
	TypeNCName
	TypeID
	TypeIDREF
	TypeENTITY
	TypeBoolean
	TypeDecimal
	TypeInteger
	TypeNonPositiveInteger
	TypeNegativeInteger
	TypeLong
	TypeInt
	TypeShort
	TypeByte
	TypeNonNegativeInteger
	TypeUnsignedLong
	TypeUnsignedInt
	TypeUnsignedShort
	TypeUnsignedByte
	TypePositiveInteger
	TypeFloat
	TypeDouble
	TypeDuration
	TypeYearMonthDuration
	TypeDayTimeDuration
	TypeDateTime
	TypeDateTimeStamp
	TypeDate
	TypeTime
	TypeGYearMonth
	TypeGYear
	TypeGMonthDay
	TypeGDay
	TypeGMonth
	TypeHexBinary
	TypeBase64Binary
	TypeAnyURI
	TypeQName
	TypeNOTATION
	// typeNumeric is the union xs:numeric (double, float, decimal); only in sequence types.
	typeNumeric
	// TypeAnyType, TypeAnySimpleType and TypeUntyped are not atomic: they appear as type annotations of
	// nodes (NodeType, Node.TypeAnnotation) and in the tests element(*, T) and attribute(*, T).
	TypeAnyType
	TypeAnySimpleType
	TypeUntyped
	// TypeNMTOKENS, TypeIDREFS and TypeENTITIES are the built-in list types; like the three above they
	// are only type annotations of nodes.
	TypeNMTOKENS
	TypeIDREFS
	TypeENTITIES
	typeError
	numTypes
)

type typeInfo struct {
	name string
	base Type
}

var typeTable = [numTypes]typeInfo{
	TypeAnyAtomic:          {"anyAtomicType", TypeAnySimpleType},
	TypeUntypedAtomic:      {"untypedAtomic", TypeAnyAtomic},
	TypeString:             {"string", TypeAnyAtomic},
	TypeNormalizedString:   {"normalizedString", TypeString},
	TypeToken:              {"token", TypeNormalizedString},
	TypeLanguage:           {"language", TypeToken},
	TypeNMTOKEN:            {"NMTOKEN", TypeToken},
	TypeName:               {"Name", TypeToken},
	TypeNCName:             {"NCName", TypeName},
	TypeID:                 {"ID", TypeNCName},
	TypeIDREF:              {"IDREF", TypeNCName},
	TypeENTITY:             {"ENTITY", TypeNCName},
	TypeBoolean:            {"boolean", TypeAnyAtomic},
	TypeDecimal:            {"decimal", TypeAnyAtomic},
	TypeInteger:            {"integer", TypeDecimal},
	TypeNonPositiveInteger: {"nonPositiveInteger", TypeInteger},
	TypeNegativeInteger:    {"negativeInteger", TypeNonPositiveInteger},
	TypeLong:               {"long", TypeInteger},
	TypeInt:                {"int", TypeLong},
	TypeShort:              {"short", TypeInt},
	TypeByte:               {"byte", TypeShort},
	TypeNonNegativeInteger: {"nonNegativeInteger", TypeInteger},
	TypeUnsignedLong:       {"unsignedLong", TypeNonNegativeInteger},
	TypeUnsignedInt:        {"unsignedInt", TypeUnsignedLong},
	TypeUnsignedShort:      {"unsignedShort", TypeUnsignedInt},
	TypeUnsignedByte:       {"unsignedByte", TypeUnsignedShort},
	TypePositiveInteger:    {"positiveInteger", TypeNonNegativeInteger},
	TypeFloat:              {"float", TypeAnyAtomic},
	TypeDouble:             {"double", TypeAnyAtomic},
	TypeDuration:           {"duration", TypeAnyAtomic},
	TypeYearMonthDuration:  {"yearMonthDuration", TypeDuration},
	TypeDayTimeDuration:    {"dayTimeDuration", TypeDuration},
	TypeDateTime:           {"dateTime", TypeAnyAtomic},
	TypeDateTimeStamp:      {"dateTimeStamp", TypeDateTime},
	TypeDate:               {"date", TypeAnyAtomic},
	TypeTime:               {"time", TypeAnyAtomic},
	TypeGYearMonth:         {"gYearMonth", TypeAnyAtomic},
	TypeGYear:              {"gYear", TypeAnyAtomic},
	TypeGMonthDay:          {"gMonthDay", TypeAnyAtomic},
	TypeGDay:               {"gDay", TypeAnyAtomic},
	TypeGMonth:             {"gMonth", TypeAnyAtomic},
	TypeHexBinary:          {"hexBinary", TypeAnyAtomic},
	TypeBase64Binary:       {"base64Binary", TypeAnyAtomic},
	TypeAnyURI:             {"anyURI", TypeAnyAtomic},
	TypeQName:              {"QName", TypeAnyAtomic},
	TypeNOTATION:           {"NOTATION", TypeAnyAtomic},
	typeNumeric:            {"numeric", TypeAnyAtomic},
	TypeAnyType:            {"anyType", TypeInvalid},
	TypeAnySimpleType:      {"anySimpleType", TypeAnyType},
	TypeUntyped:            {"untyped", TypeAnyType},
	TypeNMTOKENS:           {"NMTOKENS", TypeAnySimpleType},
	TypeIDREFS:             {"IDREFS", TypeAnySimpleType},
	TypeENTITIES:           {"ENTITIES", TypeAnySimpleType},
	typeError:              {"error", TypeAnySimpleType},
}

var typeByName = func() map[string]Type {
	m := make(map[string]Type, numTypes)
	for t := Type(1); t < numTypes; t++ {
		m[typeTable[t].name] = t
	}
	return m
}()

// String returns the name of the type with the prefix xs, such as "xs:integer".
func (t Type) String() string {
	if t == TypeInvalid || t >= numTypes {
		return "invalid"
	}
	return "xs:" + typeTable[t].name
}

// Local returns the local name of the type in the namespace NamespaceXS.
func (t Type) Local() string {
	if t == TypeInvalid || t >= numTypes {
		return ""
	}
	return typeTable[t].name
}

// Base returns the type this type is derived from by restriction; TypeInvalid for xs:anyAtomicType.
func (t Type) Base() Type {
	if t <= TypeAnyAtomic || t >= typeNumeric {
		return TypeInvalid
	}
	return typeTable[t].base
}

// DerivesFrom reports whether t is base or is derived from it by restriction.
func (t Type) DerivesFrom(base Type) bool {
	if t == base {
		return t != TypeInvalid
	}
	if base == typeNumeric {
		p := t.primitive()
		return p == TypeDouble || p == TypeFloat || p == TypeDecimal
	}
	for t != TypeInvalid && t < numTypes {
		if t == base {
			return true
		}
		t = typeTable[t].base
	}
	return false
}

// atomic: the type is atomic (it can be the type of a value).
func (t Type) atomic() bool { return t >= TypeAnyAtomic && t <= TypeNOTATION }

// primitive returns the primitive type the type derives from (xs:integer gives xs:decimal); for
// xs:untypedAtomic and xs:anyAtomicType the same type. Derived duration types stay themselves where the rules
// of casting and comparison tell them apart: the caller then asks directly.
func (t Type) primitive() Type {
	for t > TypeAnyAtomic && t < typeNumeric {
		b := typeTable[t].base
		if b == TypeAnyAtomic {
			return t
		}
		t = b
	}
	return t
}

func (t Type) isNumeric() bool {
	p := t.primitive()
	return p == TypeDouble || p == TypeFloat || p == TypeDecimal
}

func (t Type) isInteger() bool { return t.DerivesFrom(TypeInteger) }

func (t Type) isStringLike() bool {
	p := t.primitive()
	return p == TypeString || p == TypeAnyURI || p == TypeUntypedAtomic
}

// TypeByName returns the built-in atomic type with the given local name in the namespace NamespaceXS.
func TypeByName(local string) (Type, bool) {
	t, ok := typeByName[local]
	if !ok || !t.atomic() {
		return TypeInvalid, false
	}
	return t, true
}
