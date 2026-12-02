package formatter

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
	"github.com/cwarden/go-diff/diffmatchpatch"
	"github.com/octoberswimmer/apexfmt/parser"

	log "github.com/sirupsen/logrus"
)

type testErrorListener struct {
	*antlr.DefaultErrorListener
	t *testing.T
}

func (e *testErrorListener) SyntaxError(_ antlr.Recognizer, _ interface{}, line, column int, msg string, _ antlr.RecognitionException) {
	e.t.Error("Parse Error: line " + strconv.Itoa(line) + ":" + strconv.Itoa(column) + " " + msg)
}

// assertIdempotent re-parses and re-formats already-formatted output and
// fails if the result differs, i.e. format(format(x)) != format(x). This
// guards every table-driven case against formatter round-trip instability.
func assertIdempotent(t *testing.T, formatted string, parse func(*parser.ApexParser) antlr.RuleNode) {
	input := antlr.NewInputStream(formatted)
	lexer := parser.NewApexLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

	p := parser.NewApexParser(stream)
	p.RemoveErrorListeners()
	p.AddErrorListener(&testErrorListener{t: t})

	v := NewFormatVisitor(stream)
	out, ok := v.visitRule(parse(p)).(string)
	if !ok {
		t.Errorf("idempotency: unexpected result re-parsing formatted apex")
		return
	}
	out = removeExtraCommentIndentation(out)
	if out != formatted {
		t.Errorf("not idempotent: format(format(x)) != format(x)\nfirst:\n%q\nsecond:\n%q\n", formatted, out)
	}
}

func TestStatement(t *testing.T) {
	if testing.Verbose() {
		log.SetLevel(log.TraceLevel)
		log.SetFormatter(&log.TextFormatter{
			DisableQuote: true,
		})
	}
	tests :=
		[]struct {
			input  string
			output string
		}{
			{
				`Account a = new Account(Name='Acme', RecordTypeId=myRecordTypeId, BillingCity='Los Angeles', BillingState = 'CA');`,
				`Account a = new Account(
	Name = 'Acme',
	RecordTypeId = myRecordTypeId,
	BillingCity = 'Los Angeles',
	BillingState = 'CA'
);`},

			{
				`System.runAs(u) {
   facility = Fixtures.account().put(Schema.Account.RecordTypeId, facilityRecordType).put(Schema.Account.HealthCloudGA__SourceSystemId__c, '0001')
      .put(Schema.Account.Patient_Owner__c, u.Id)
      .save();
}`, `System.runAs(u) {
	facility = Fixtures.account()
		.put(Schema.Account.RecordTypeId, facilityRecordType)
		.put(Schema.Account.HealthCloudGA__SourceSystemId__c, '0001')
		.put(Schema.Account.Patient_Owner__c, u.Id)
		.save();
}`},

			{

				`System.assertEquals(UserInfo.getUserId(), [SELECT OwnerId FROM Account WHERE Id = :person.Id].OwnerId, 'Account should be owned by correct user');`,
				`System.assertEquals(UserInfo.getUserId(), [SELECT OwnerId FROM Account WHERE Id = :person.Id].OwnerId, 'Account should be owned by correct user');`},
			{
				`System.assert(lsr[0].getErrors()[0].getMessage().contains(constants.ERR_MSG_NO_CLIENT_DEMOGRAPHICS), 'error message');`,
				`System.assert(lsr[0].getErrors()[0].getMessage().contains(constants.ERR_MSG_NO_CLIENT_DEMOGRAPHICS), 'error message');`,
			},

			{
				`System.assertEquals(12, leftShift << 2, 'left shift should multiply by powers of two');`,
				`System.assertEquals(12, leftShift << 2, 'left shift should multiply by powers of two');`,
			},
			{
				`System.assertEquals(-4, rightShift >> 2, 'signed right shift should preserve sign bit');`,
				`System.assertEquals(-4, rightShift >> 2, 'signed right shift should preserve sign bit');`,
			},
			{
				`System.assertEquals(2147483647, unsignedShift >>> 1, 'unsigned right shift should fill with zeros');`,
				`System.assertEquals(2147483647, unsignedShift >>> 1, 'unsigned right shift should fill with zeros');`,
			},

			{
				`RecordType referralType = [ SELECT Id FROM RecordType WHERE SobjectType = 'Contact' AND DeveloperName = 'Referral_Contact' ];`,
				`RecordType referralType = [
	SELECT
		Id
	FROM
		RecordType
	WHERE
		SobjectType = 'Contact' AND
		DeveloperName = 'Referral_Contact'
];`},

			{
				`update [SELECT Id FROM Territory_Coverage__c WHERE Named_Account__c IN :accountIds];`,
				`update [SELECT Id FROM Territory_Coverage__c WHERE Named_Account__c IN :accountIds];`,
			},

			{
				`for (Referral__c ref : [SELECT Summary_Name__c, Name FROM Referral__c WHERE Id IN :referralIdSet]) {
  System.assertEquals(ref.Name, ref.Summary_Name__c);
}`,
				`for (Referral__c ref : [
	SELECT
		Summary_Name__c,
		Name
	FROM
		Referral__c
	WHERE
		Id IN :referralIdSet
]) {
	System.assertEquals(ref.Name, ref.Summary_Name__c);
}`},

			{
				`for (Referral__c ref : [SELECT Name FROM Referral__c WHERE Id IN :referralIdSet]) {
  System.assertEquals('test', ref.Summary_Name__c);
}`,
				`for (Referral__c ref : [SELECT Name FROM Referral__c WHERE Id IN :referralIdSet]) {
	System.assertEquals('test', ref.Summary_Name__c);
}`},

			{
				`if (!r.isSuccess()) {
   throw new BenefitCheckNotificationException(
      'Failed to send Benefit Check notification.  First error: ' +
         r.getErrors()[0].getMessage()
   );
}`,
				`if (!r.isSuccess()) {
	throw new BenefitCheckNotificationException(
		'Failed to send Benefit Check notification.  First error: ' +
			r.getErrors()[0].getMessage()
	);
}`},

			{
				`if ((accountIds == null ||
   accountIds.isEmpty()) &&
   (contactIds == null ||
      contactIds.isEmpty())) {
   return null;
}`,
				`if ((accountIds == null || accountIds.isEmpty()) &&
	(contactIds == null || contactIds.isEmpty())) {
	return null;
}`},

			{
				`if (condition) statement(); else statement2();`,
				`if (condition) {
	statement();
} else {
	statement2();
}`},

			{
				`while (condition) statement();`,
				`while (condition) {
	statement();
}`},

			{
				`while (![SELECT Id, Name, Type, Phone FROM Account].isEmpty()) statement();`,
				`while (![
	SELECT
		Id,
		Name,
		Type,
		Phone
	FROM
		Account
].isEmpty()) {
	statement();
}`},

			{
				`return new List<CountryZip>{
   new CountryZip( new Territory_Zip_Lookup__c( Id = zip.Id, Name = zip.Name, City__c = zip.City__c, State_2_Letter_Code__c = zip.State_2_Letter_Code__c, Country__c = zip.Country__c))
};`,
				`return new List<CountryZip>{
	new CountryZip(
		new Territory_Zip_Lookup__c(
			Id = zip.Id,
			Name = zip.Name,
			City__c = zip.City__c,
			State_2_Letter_Code__c = zip.State_2_Letter_Code__c,
			Country__c = zip.Country__c
		)
	)
};`},

			{
				`Opportunity o = new Opportunity(
Name = 'My Opportunity',
   AccountId = a.Id,
   StageName = 'Contract Requested/verbal',
   Amount = 1,
   CloseDate = Date.today() + 10
);`,
				// VisitArguments
				`Opportunity o = new Opportunity(
	Name = 'My Opportunity',
	AccountId = a.Id,
	StageName = 'Contract Requested/verbal',
	Amount = 1,
	CloseDate = Date.today() + 10
);`},

			{
				`Psychological__c psyc = Fixtures.psychological(inq).put(Psychological__c.RecordTypeId, Schema.SObjectType.Psychological__c.getRecordTypeInfosByDeveloperName().get('ICD_10').getRecordTypeId()).put(Psychological__c.Diagnosis_Lookup__c, newDiagnosis[0].Id).save();`,
				`Psychological__c psyc = Fixtures.psychological(inq)
	.put(Psychological__c.RecordTypeId, Schema.SObjectType.Psychological__c.getRecordTypeInfosByDeveloperName()
		.get('ICD_10')
		.getRecordTypeId())
	.put(Psychological__c.Diagnosis_Lookup__c, newDiagnosis[0].Id)
	.save();`},

			{
				`this.assertPassed(Assert.isNumericallyInner(2, '~0.5', 2.4, null));`,
				`this.assertPassed(Assert.isNumericallyInner(2, '~0.5', 2.4, null));`},

			{
				`assertFailed(Assert.consistOfInner(new List<Object>{ a, b }, new List<Object>{ b, c }, 'doodle'), 'doodle: expected (1, 2) to consist of (2, 3)\nextra elements:\n\t(1)\nmissing elements:\n\t(3)');`,
				`assertFailed(Assert.consistOfInner(new List<Object>{ a, b }, new List<Object>{ b, c }, 'doodle'),
	'doodle: expected (1, 2) to consist of (2, 3)\nextra elements:\n\t(1)\nmissing elements:\n\t(3)');`},

			{
				`if (cl_record.Last_Placement__c == true &&
					(Trigger.isInsert || (Trigger.isUpdate && cl_record.Last_Placement__c != Trigger.OldMap.get(cl_record.Id).Last_Placement__c))) {x=1;}`,
				`if (cl_record.Last_Placement__c == true &&
	(Trigger.isInsert ||
		(Trigger.isUpdate &&
			cl_record.Last_Placement__c != Trigger.OldMap.get(cl_record.Id).Last_Placement__c))) {
	x = 1;
}`},
			{
				`for (Integer i = 0, len = entries.size(); i < len; i++) { System.debug(i); }`,
				`for (Integer i = 0, len = entries.size(); i < len; i++) {
	System.debug(i);
}`},
			{
				`for (i = 0, j = 1; i < 10; i++, j++) { System.debug(i + j); }`,
				`for (i = 0, j = 1; i < 10; i++, j++) {
	System.debug(i + j);
}`},
			{
				// Don't wrap at what might be an inner class
				`CRC_Inquiry__c inquiry1 = Fixtures.InquiryFactory.inquiry(program1).standardInquiry().patient(patient1).save();`,
				`CRC_Inquiry__c inquiry1 = Fixtures.InquiryFactory.inquiry(program1)
	.standardInquiry()
	.patient(patient1)
	.save();`},

			{
				`return 'lorem' + 'ipsum' + '\n' +
					'lorem' + 'ipsum' + '\n' +
					'lorem' + 'ipsum' + '\n' +
					'lorem' + 'ipsum' + '\n' +
					'lorem' + 'ipsum' + '\n' +
					'lorem' + 'ipsum';
					`,
				`return 'lorem' + 'ipsum' + '\n' + 'lorem' + 'ipsum' +
	'\n' +
	'lorem' +
	'ipsum' +
	'\n' +
	'lorem' +
	'ipsum' +
	'\n' +
	'lorem' +
	'ipsum' +
	'\n' +
	'lorem' +
	'ipsum';`},

			{
				`Id originalGroupId = ql.SBQQ__RenewedSubscription__r.SBQQ__QuoteLine__r.SBQQ__Group__c != null ?  ql.SBQQ__RenewedSubscription__r.SBQQ__QuoteLine__r.SBQQ__Group__c : ql.SBQQ__UpgradedSubscription__r.SBQQ__QuoteLine__r.SBQQ__Group__c;`,
				`Id originalGroupId = ql.SBQQ__RenewedSubscription__r.SBQQ__QuoteLine__r.SBQQ__Group__c != null ?
	ql.SBQQ__RenewedSubscription__r.SBQQ__QuoteLine__r.SBQQ__Group__c :
	ql.SBQQ__UpgradedSubscription__r.SBQQ__QuoteLine__r.SBQQ__Group__c;`},

			{
				`List<SBQQ__QuoteLineGroup__c> originalGroups = Database.query('SELECT ' + String.join(new List<String>(qlgfields.keySet()), ',') + ' FROM SBQQ__QuoteLineGroup__c WHERE Id IN :originalGroupIds');`,
				`List<SBQQ__QuoteLineGroup__c> originalGroups = Database.query('SELECT ' +
	String.join(new List<String>(qlgfields.keySet()), ',') +
	' FROM SBQQ__QuoteLineGroup__c WHERE Id IN :originalGroupIds');`},

			{
				`public static final List<Schema.SObjectField> MY_IMPORTANT_FIELDS = new List<Schema.SObjectField>{ My_Object__c.The_Field__c, My_Object__c.The_Better_Field__c };`,
				`public static final List<Schema.SObjectField> MY_IMPORTANT_FIELDS = new List<Schema.SObjectField>{
	My_Object__c.The_Field__c,
	My_Object__c.The_Better_Field__c
};`},

			{
				`Error__c[] errorLogs = new Error__c[0];`,
				`Error__c[] errorLogs = new Error__c[0];`},
			{
				`String[][][][][] matrix = new String[][][][][]{};`,
				`String[][][][][] matrix = new String[][][][][]{};`},
			{
				`Integer[][] numGroups = new Integer[][]{new Integer[]{1,2},new Integer[]{3}};`,
				`Integer[][] numGroups = new Integer[][]{
	new Integer[]{ 1, 2 },
	new Integer[]{ 3 }
};`},
			{
				`Account[][] accountGroups = new Account[][]{new Account[]{new Account(Name='A')},new Account[]{new Account(Name='B'),new Account(Name='C')}};`,
				`Account[][] accountGroups = new Account[][]{
	new Account[]{ new Account(Name = 'A') },
	new Account[]{ new Account(Name = 'B'), new Account(Name = 'C') }
};`},
			{
				`upsert myAccount External_Id__c;`,
				`upsert myAccount External_Id__c;`},
			{
				`List<SObjectField> fs =Schema.getGlobalDescribe().get('MemberPlan').getDescribe().fields.getMap().values();`,
				`List<SObjectField> fs = Schema.getGlobalDescribe()
	.get('MemberPlan')
	.getDescribe().fields.getMap()
	.values();`},
			{
				`Account a=[SELECT Id FROM Account WHERE Id = '001000000FAKEID']??defaultAccount;`,
				`Account a = [SELECT Id FROM Account WHERE Id = '001000000FAKEID'] ?? defaultAccount;`},
			{
				`BatchScheduleManager manager = new BatchScheduleManager(
OneDayDischargeFollowUp.class.getName(),
OneDayDischargeFollowUp.batchJobName,
OneDayDischargeFollowUp.twoHoursDelay,
1
);`,
				`BatchScheduleManager manager = new BatchScheduleManager(
	OneDayDischargeFollowUp.class.getName(),
	OneDayDischargeFollowUp.batchJobName,
	OneDayDischargeFollowUp.twoHoursDelay,
	1
);`},
			{
				`while(true);`,
				`while (true);`},
			{
				`do statement(); while(condition);`,
				`do {
	statement();
} while (condition);`,
			},
			{
				`do {
if (true) {
statement();
statement2();
}
}
while(condition);`,
				`do {
	if (true) {
		statement();
		statement2();
	}
} while (condition);`,
			},
			{
				`try { method(); } catch (FirstException e) { caught(); } catch (SecondException e) { caught(); }`,
				`try {
	method();
} catch (FirstException e) {
	caught();
} catch (SecondException e) {
	caught();
}`,
			},
			{
				`try { method(); } catch (FirstException e) { caught(); } finally { andThen(); }`,
				`try {
	method();
} catch (FirstException e) {
	caught();
} finally {
	andThen();
}`,
			},
			{
				`for (Campaign campaign : results) resultList.add(campaign.Group__c);`,
				`for (Campaign campaign : results) {
	resultList.add(campaign.Group__c);
}`},
			{
				`Boolean stepDownOpportunity = recordQualifies &&
	(i == 0 || ce.Inquiry__c != found[i - 1].Inquiry__c ||
			(updatedTo.containsKey(found[i - 1].Id) ? !updatedTo.get(found[i - 1].Id) : !found[i - 1].Eligible_To_Change__c));`,
				`Boolean stepDownOpportunity = recordQualifies &&
	(i == 0 ||
		ce.Inquiry__c != found[i - 1].Inquiry__c ||
		(updatedTo.containsKey(found[i - 1].Id) ?
			!updatedTo.get(found[i - 1].Id) :
			!found[i - 1].Eligible_To_Change__c));`,
			},
			{
				`inquiry.Admitted_Day__c = ('0' + dayOfWeek) + '-' + dayAbbreviation;`,
				`inquiry.Admitted_Day__c = ('0' + dayOfWeek) + '-' + dayAbbreviation;`,
			},
			{
				`String a = 'Fran\u00E7ois';`,
				`String a = 'Fran\u00E7ois';`,
			},
			{
				`switch on Schema.Account.getSobjectType().newSObject() { when Schema.Account a { system.debug('doot'); } }`,
				`switch on Schema.Account.getSobjectType().newSObject() {
	when Schema.Account a {
		system.debug('doot');
	}
}`,
			},
			{
				`go(a, // line comment in args
b);`,
				`go(a, // line comment in args
b);`,
			},
			{
				`Integer i = new doot(go(a, b)).then();`,
				`Integer i = new doot(go(a, b)).then();`,
			},
			{
				`System.runAs(user) {
	Fixtures.MegaOrder mo = new Fixtures.MegaOrderFactory()
		.setOrderFac(Fixtures.order()
			.put(Order__c.Shipping_Destination__c, Fixtures.shippingDestination()
				.save().Id)
			.put(Order__c.Subtotal__c, 100) // We need any value here
		).usingShipCompliant(true)
		.save();
}`,
				`System.runAs(user) {
	Fixtures.MegaOrder mo = new Fixtures.MegaOrderFactory()
			.setOrderFac(Fixtures.order()
				.put(Order__c.Shipping_Destination__c, Fixtures.shippingDestination()
					.save().Id)
				.put(Order__c.Subtotal__c, 100) // We need any value here
			)
			.usingShipCompliant(true)
			.save();
}`,
			},
			{
				`return Database.getQueryLocator(
   [
      SELECT
         TYPEOF What
            WHEN Account_Profile__c THEN Account__c, Marketing_Team__c
         END
      FROM Event
      WHERE WhatId IN :this.oldAccountProfileIds
   ]
);`,
				`return Database.getQueryLocator([
	SELECT
		TYPEOF What
		WHEN
			Account_Profile__c
		THEN
			Account__c,
			Marketing_Team__c
		END
	FROM
		Event
	WHERE
		WhatId IN :this.oldAccountProfileIds
]);`,
			},
			{
				`return [
   SELECT
      TYPEOF Subject
         WHEN Account THEN Name, AccountNumber
         ELSE Id
      END
   FROM SurveySubject
];`,
				`return [
	SELECT
		TYPEOF Subject
		WHEN
			Account
		THEN
			Name,
			AccountNumber
		ELSE
			Id
		END
	FROM
		SurveySubject
];`,
			},
			{
				`Account a = new Account(
Name = 'Acme',
Type = 'Something', // a comment
BillingPostalCode = '90210'
);`,
				`Account a = new Account(
	Name = 'Acme',
	Type = 'Something', // a comment
	BillingPostalCode = '90210'
);`,
			},
			{
				`insert as system acct;`,
				`insert as system acct;`,
			},
			{
				`insert as user acct;`,
				`insert as user acct;`,
			},
			{
				`update as system accounts;`,
				`update as system accounts;`,
			},
			{
				`update as user accounts;`,
				`update as user accounts;`,
			},
			{
				`delete as system records;`,
				`delete as system records;`,
			},
			{
				`delete as user records;`,
				`delete as user records;`,
			},
			{
				`upsert as system items;`,
				`upsert as system items;`,
			},
			{
				`upsert as user items;`,
				`upsert as user items;`,
			},
			{
				`upsert as system items Account.External_ID__c;`,
				`upsert as system items Account.External_ID__c;`,
			},
			{
				`upsert as user items Account.External_ID__c;`,
				`upsert as user items Account.External_ID__c;`,
			},
			{
				`undelete as system records;`,
				`undelete as system records;`,
			},
			{
				`undelete as user records;`,
				`undelete as user records;`,
			},
			{
				`merge as user masterAccount duplicateAccount;`,
				`merge as user masterAccount duplicateAccount;`,
			},
			{
				`MERGE AS SYSTEM masterAccount duplicates;`,
				`merge as system masterAccount duplicates;`,
			},
			{
				`switch on x { when -5L { return; } when +5 { return; } when - -5, +-6L { return; } when (-7L) { return; } }`,
				`switch on x {
	when -5L {
		return;
	}
	when +5 {
		return;
	}
	when - -5, +-6L {
		return;
	}
	when (-7L) {
		return;
	}
}`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id, toLabel(Name), convertCurrency(AnnualRevenue), FORMAT(convertCurrency(AnnualRevenue)))];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(
			Id,
			TOLABEL(Name),
			CONVERTCURRENCY(AnnualRevenue),
			FORMAT(CONVERTCURRENCY(AnnualRevenue))
		)
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(toLabel(Name), Id, Phone)];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(TOLABEL(Name), Id, Phone)
];`,
			},
			// Qualified enum values in when clauses
			{
				`switch on x { when System.LoggingLevel.DEBUG, ns.Outer.Kind.FIRST { } when (Other.VALUE) { } when VALUE { } when else { } }`,
				`switch on x {
	when System.LoggingLevel.DEBUG, ns.Outer.Kind.FIRST {}
	when (Other.VALUE) {}
	when VALUE {}
	when else {}
}`,
			},
			// Multiline string literals in SOQL and SOSL values
			{
				`List<Account> r = [SELECT Id FROM Account WHERE Name = '''
Acme'''];`,
				`List<Account> r = [SELECT Id FROM Account WHERE Name = '''
Acme'''];`,
			},
			{
				`List<Account> r = [SELECT Id FROM Account WHERE Name IN ('a', '''
b''')];`,
				`List<Account> r = [SELECT Id FROM Account WHERE Name IN ('a', '''
b''')];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = '''
Global'''];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = '''
Global'''];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK IN ('a', '''
b''')];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK IN ('a', '''
b''')];`,
			},
			{
				`List<Account> r = [SELECT Id FROM Account WHERE DISTANCE(BillingAddress, GEOLOCATION(1, 2), '''
mi''') < 10];`,
				`List<Account> r = [SELECT Id FROM Account WHERE DISTANCE(BillingAddress, GEOLOCATION(1, 2), '''
mi''') < 10];`,
			},
			{
				`List<Account> r = [SELECT Id FROM Account WHERE Name LIKE '''
Ac%''' AND Tags__c INCLUDES ('''
x''')];`,
				`List<Account> r = [
	SELECT
		Id
	FROM
		Account
	WHERE
		Name LIKE '''
Ac%''' AND
		Tags__c INCLUDES ('''
x''')
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK = '''
n'''];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK = '''
n'''];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH PRICEBOOKID = '''
p'''];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH PRICEBOOKID = '''
p'''];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH METADATA = '''
LABELS'''];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH METADATA = '''
LABELS'''];`,
			},
			// A SOSL query that scores at most 3 (the search string, each clause, and each RETURNING
			// object plus its fields and clauses) stays on one line
			{
				`List<List<SObject>> r = [find 'Acme' in all fields returning Account];`,
				`List<List<SObject>> r = [FIND 'Acme' IN ALL FIELDS RETURNING Account];`,
			},
			{
				`List<List<SObject>> r = [FIND :term RETURNING Account(Name)];`,
				`List<List<SObject>> r = [FIND :term RETURNING Account(Name)];`,
			},
			{
				`System.debug([FIND 'Acme' RETURNING Contact]);`,
				`System.debug([FIND 'Acme' RETURNING Contact]);`,
			},
			// A SOSL query that scores more than 3 is wrapped, as a SOQL query is
			{
				`List<List<SObject>> r = [FIND 'Acme' IN ALL FIELDS RETURNING Account LIMIT 10];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	IN ALL FIELDS
	RETURNING
		Account
	LIMIT 10
];`,
			},
			{
				`List<List<SObject>> r = [FIND :term RETURNING Account(Id, Name)];`,
				`List<List<SObject>> r = [
	FIND :term
	RETURNING
		Account(Id, Name)
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account, Contact, Lead];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account,
		Contact,
		Lead
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DATA CATEGORY Geography__c AT Asia__c AND Product__c BELOW All__c];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account
	WITH DATA CATEGORY Geography__c AT Asia__c AND Product__c BELOW All__c
];`,
			},
			{
				`System.debug([FIND 'Acme' RETURNING Account(Id, Name)]);`,
				`System.debug([
	FIND 'Acme'
	RETURNING
		Account(Id, Name)
]);`,
			},
			// A RETURNING object whose fields and clauses fit in 80 characters stays on one line;
			// a longer one, or one with several conditions or a line comment, is wrapped
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id, Name, AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA)];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(Id, Name, AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA)
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id, Name, AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA)];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(
			Id,
			Name,
			AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
		)
];`,
			},
			{
				`List<List<SObject>> r = [FIND :term IN NAME FIELDS RETURNING Account(Id, Name, Industry, AnnualRevenue, NumberOfEmployees, BillingCity WHERE Industry = 'Tech' ORDER BY Name DESC, Id LIMIT 5 OFFSET 2), Lead];`,
				`List<List<SObject>> r = [
	FIND :term
	IN NAME FIELDS
	RETURNING
		Account(
			Id,
			Name,
			Industry,
			AnnualRevenue,
			NumberOfEmployees,
			BillingCity
			WHERE
				Industry = 'Tech'
			ORDER BY
				Name DESC,
				Id
			LIMIT 5
			OFFSET 2
		),
		Lead
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id WHERE Industry = 'Tech' AND AnnualRevenue > 100)];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(
			Id
			WHERE
				Industry = 'Tech' AND
				AnnualRevenue > 100
		)
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id, // the id
Name), Contact];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(
			Id, // the id
			Name
		),
		Contact
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id, Name USING ListView = Recent)];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(Id, Name USING LISTVIEW = Recent)
];`,
			},
			// Functions in the field list of a RETURNING object, in upper case
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Id, toLabel(Name))];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(Id, TOLABEL(Name))
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(Name, convertCurrency(Amount))];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(Name, CONVERTCURRENCY(Amount))
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(AnnualRevenue, FORMAT(convertCurrency(AnnualRevenue)))];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(AnnualRevenue, FORMAT(CONVERTCURRENCY(AnnualRevenue)))
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(AnnualRevenue, FORMAT(MIN(CloseDate)))];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(AnnualRevenue, FORMAT(MIN(CloseDate)))
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(FORMAT(LastModifiedDate))];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(FORMAT(LastModifiedDate))];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account(toLabel(Name), Id, convertCurrency(Amount), Phone)];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account(TOLABEL(Name), Id, CONVERTCURRENCY(Amount), Phone)
];`,
			},
			// Each SOSL WITH clause, with its keywords in upper case
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with division = 'Global'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = 'Global'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = :division];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = :division];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DATA CATEGORY Geography__c AT (Asia__c, Europe__c) AND Product__c BELOW All__c];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account
	WITH DATA CATEGORY Geography__c AT (Asia__c, Europe__c) AND Product__c BELOW All__c
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SNIPPET];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SNIPPET];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SNIPPET (target_length=120)];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SNIPPET (TARGET_LENGTH = 120)];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK IN ('a','b')];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK IN ('a', 'b')];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK = 'a'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK = 'a'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH PRICEBOOKID = '01s'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH PRICEBOOKID = '01s'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH METADATA = 'LABELS'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH METADATA = 'LABELS'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SPELL_CORRECTION = :correct];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SPELL_CORRECTION = :correct];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with spell_correction = :settings.Correct__c];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SPELL_CORRECTION = :settings.Correct__c];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SPELL_CORRECTION = TRUE];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SPELL_CORRECTION = true];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = :settings.Division__c];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH DIVISION = :settings.Division__c];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with network = 'a'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK = 'a'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with pricebookid = '01s'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH PRICEBOOKID = '01s'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with metadata = 'LABELS'];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH METADATA = 'LABELS'];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with snippet];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH SNIPPET];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account with network in ('a')];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account WITH NETWORK IN ('a')];`,
			},
			// Several SOSL WITH clauses, each on its own line
			{
				`List<List<SObject>> r = [FIND 'Acme' returning Account with snippet (target_length = 120) with spell_correction = :correct with network in ('a','b','c')];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	RETURNING
		Account
	WITH SNIPPET (TARGET_LENGTH = 120)
	WITH SPELL_CORRECTION = :correct
	WITH NETWORK IN ('a', 'b', 'c')
];`,
			},
			{
				`List<List<SObject>> r = [FIND 'Acme' IN ALL FIELDS RETURNING Account(Id, Name WHERE Name LIKE 'A%' ORDER BY Name LIMIT 10), Contact(Id, FirstName, LastName) WITH DIVISION = 'Global' WITH DATA CATEGORY Geography__c AT (Asia__c, Europe__c) AND Product__c BELOW All__c WITH SNIPPET (TARGET_LENGTH = 120) LIMIT 50];`,
				`List<List<SObject>> r = [
	FIND 'Acme'
	IN ALL FIELDS
	RETURNING
		Account(Id, Name WHERE Name LIKE 'A%' ORDER BY Name LIMIT 10),
		Contact(Id, FirstName, LastName)
	WITH DIVISION = 'Global'
	WITH DATA CATEGORY Geography__c AT (Asia__c, Europe__c) AND Product__c BELOW All__c
	WITH SNIPPET (TARGET_LENGTH = 120)
	LIMIT 50
];`,
			},
			// Qualified when values, written without whitespace
			{
				`switch on x { when System . LoggingLevel . ERROR { } }`,
				`switch on x {
	when System.LoggingLevel.ERROR {}
}`,
			},
			{
				`switch on x { when ( ( Other.VALUE ) ), (ns.Kind.B) { } }`,
				`switch on x {
	when ((Other.VALUE)), (ns.Kind.B) {}
}`,
			},
			{
				`switch on x {
// before
when System.LoggingLevel.DEBUG { // after value
}
when else {}
}`,
				`switch on x {
	// before
	when System.LoggingLevel.DEBUG { // after value
	}
	when else {}
}`,
			},
			{
				`switch on x { when System.LoggingLevel.DEBUG, System.LoggingLevel.FINE, System.LoggingLevel.FINER, System.LoggingLevel.FINEST, System.LoggingLevel.INFO { } }`,
				`switch on x {
	when
		System.LoggingLevel.DEBUG,
		System.LoggingLevel.FINE,
		System.LoggingLevel.FINER,
		System.LoggingLevel.FINEST,
		System.LoggingLevel.INFO {}
}`,
			},
			{
				`switch on x { when System.LoggingLevel.ERROR { System.debug('e'); } when else { return; } }`,
				`switch on x {
	when System.LoggingLevel.ERROR {
		System.debug('e');
	}
	when else {
		return;
	}
}`,
			},
			// When values longer than 80 characters, joined with ", ", are written one to a
			// line after "when", and the block's brace follows the last value
			{
				`switch on s { when 'aaaaaaaaaaaaaaaaaaaa', 'bbbbbbbbbbbbbbbbbbbbbbbb', 'cccccccccccccccccccccccccc', 'dddddddddddddddddddddddddd' { System.debug(1); } }`,
				`switch on s {
	when
		'aaaaaaaaaaaaaaaaaaaa',
		'bbbbbbbbbbbbbbbbbbbbbbbb',
		'cccccccccccccccccccccccccc',
		'dddddddddddddddddddddddddd' {
		System.debug(1);
	}
}`,
			},
			{
				`switch on c { when RED, GREENNNNNNNNNNNNNNNNNNNNNNN, BLUEEEEEEEEEEEEEEEEEEEEEEEEEEEE, YELLOWWWWWWWWWWWWWWWWWWW { } when else { } }`,
				`switch on c {
	when
		RED,
		GREENNNNNNNNNNNNNNNNNNNNNNN,
		BLUEEEEEEEEEEEEEEEEEEEEEEEEEEEE,
		YELLOWWWWWWWWWWWWWWWWWWW {}
	when else {}
}`,
			},
			{
				`switch on n { when 1000000000, 2000000000, 3000000000L, 4000000000L, -5000000000L, 6000000000L, 7000000000L { } }`,
				`switch on n {
	when
		1000000000,
		2000000000,
		3000000000L,
		4000000000L,
		-5000000000L,
		6000000000L,
		7000000000L {}
}`,
			},
			// 80 characters stay on one line
			{
				`switch on s { when 'aaaaaaaaaaaaaaaaaa', 'bbbbbbbbbbbbbbbbbb', 'cccccccccccccccccc', 'dddddddddddd' { } }`,
				`switch on s {
	when 'aaaaaaaaaaaaaaaaaa', 'bbbbbbbbbbbbbbbbbb', 'cccccccccccccccccc', 'dddddddddddd' {}
}`,
			},
			// 81 characters are wrapped
			{
				`switch on s { when 'aaaaaaaaaaaaaaaaaa', 'bbbbbbbbbbbbbbbbbb', 'cccccccccccccccccc', 'ddddddddddddd' { } }`,
				`switch on s {
	when
		'aaaaaaaaaaaaaaaaaa',
		'bbbbbbbbbbbbbbbbbb',
		'cccccccccccccccccc',
		'ddddddddddddd' {}
}`,
			},
			{
				`switch on s { when 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx' { } }`,
				`switch on s {
	when 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx' {}
}`,
			},
			{
				`switch on s {
when 'aaaaaaaaaaaaaaaaaaaa', // first
'bbbbbbbbbbbbbbbbbbbbbbbb', 'cccccccccccccccccccccccccc', 'dddddddddddddddddddddddddd' { }
}`,
				`switch on s {
	when
		'aaaaaaaaaaaaaaaaaaaa', // first
		'bbbbbbbbbbbbbbbbbbbbbbbb',
		'cccccccccccccccccccccccccc',
		'dddddddddddddddddddddddddd' {}
}`,
			},
			{
				`switch on s { when '''
text block value that is long''', 'eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee' { } }`,
				`switch on s {
	when
		'''
text block value that is long''',
		'eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee' {}
}`,
			},
			// FIND in upper case, with one space before the search string
			{
				`List<List<SObject>> r = [find 'Acme' RETURNING Account];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account];`,
			},
			{
				`List<List<SObject>> r = [Find 'Acme' RETURNING Account];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account];`,
			},
			{
				`List<List<SObject>> r = [ find 'Acme' RETURNING Account];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account];`,
			},
			{
				`List<List<SObject>> r = [FIND
	'Acme' RETURNING Account];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account];`,
			},
			{
				`List<List<SObject>> r = [fInD    'Acme' returning Account];`,
				`List<List<SObject>> r = [FIND 'Acme' RETURNING Account];`,
			},
			// The search string of a SOSL query, as written
			{
				`List<List<SObject>> r = [find 'Acme  find \'x\' OR "Big Co"*' IN NAME FIELDS RETURNING Account];`,
				`List<List<SObject>> r = [FIND 'Acme  find \'x\' OR "Big Co"*' IN NAME FIELDS RETURNING Account];`,
			},
		}
	dmp := diffmatchpatch.New()
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {

			input := antlr.NewInputStream(tt.input)
			lexer := parser.NewApexLexer(input)
			stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

			p := parser.NewApexParser(stream)
			p.RemoveErrorListeners()
			p.AddErrorListener(&testErrorListener{t: t})

			v := NewFormatVisitor(stream)
			out, ok := v.visitRule(p.Statement()).(string)
			if !ok {
				t.Errorf("Unexpected result parsing apex")
			}
			out = removeExtraCommentIndentation(out)
			if out != tt.output {
				diffs := dmp.DiffMain(tt.output, out, false)
				t.Errorf("unexpected format.  expected:\n%q\ngot:\n%q\ndiff:\n%s\n", tt.output, out, dmp.DiffPrettyText(diffs))
			}
			assertIdempotent(t, out, func(p *parser.ApexParser) antlr.RuleNode { return p.Statement() })
		})
	}

}

func TestMemberDeclaration(t *testing.T) {
	if testing.Verbose() {
		log.SetLevel(log.DebugLevel)

	}
	tests :=
		[]struct {
			input  string
			output string
		}{
			{
				`Boolean hasCompleteAddress { get {
  return !String.isBlank(this.upcomingClinic.Location__r.Location_Street_Address__c) && !String.isBlank(this.upcomingClinic.Location__r.Location_City__c) && !String.isBlank(this.upcomingClinic.Location__r.Location_State__c);
}}`,
				`Boolean hasCompleteAddress {
	get {
		return !String.isBlank(this.upcomingClinic.Location__r.Location_Street_Address__c) &&
			!String.isBlank(this.upcomingClinic.Location__r.Location_City__c) &&
			!String.isBlank(this.upcomingClinic.Location__r.Location_State__c);
	}
}`},
			{
				`List<SObjectField> memberPlanFields {
	get {
		if (memberPlanFields == null) {
			List<SObjectField> fs =Schema.getGlobalDescribe()
				.get('MemberPlan')
				.getDescribe().fields.getMap()
				.values();
			List<SObjectField> editable =new List<SObjectField>();

			for (SObjectField f : fs) {
				if (f != MemberPlan.LastViewedDate &&
					f != MemberPlan.LastReferencedDate) {
					editable.add(f);
				}
			}
			memberPlanfields = editable;
		}
	}
	set;
}`, `List<SObjectField> memberPlanFields {
	get {
		if (memberPlanFields == null) {
			List<SObjectField> fs = Schema.getGlobalDescribe()
				.get('MemberPlan')
				.getDescribe().fields.getMap()
				.values();
			List<SObjectField> editable = new List<SObjectField>();

			for (SObjectField f : fs) {
				if (f != MemberPlan.LastViewedDate &&
					f != MemberPlan.LastReferencedDate) {
					editable.add(f);
				}
			}
			memberPlanfields = editable;
		}
	}
	set;
}`},
			// Test DML keyword method names (allowed in standard library)
			{
				`System.PageReference delete() { return null; }`,
				`System.PageReference delete() {
	return null;
}`,
			},
			{
				`System.PageReference insert() { return null; }`,
				`System.PageReference insert() {
	return null;
}`,
			},
			{
				`System.PageReference update() { return null; }`,
				`System.PageReference update() {
	return null;
}`,
			},
			{
				`System.PageReference merge() { return null; }`,
				`System.PageReference merge() {
	return null;
}`,
			},
			{
				`System.PageReference upsert() { return null; }`,
				`System.PageReference upsert() {
	return null;
}`,
			},
			{
				`System.PageReference undelete() { return null; }`,
				`System.PageReference undelete() {
	return null;
}`,
			},
			// Test interface method declarations with DML keywords
			{
				`void delete();`,
				`void delete();`,
			},
			{
				`void insert();`,
				`void insert();`,
			},
		}
	for _, tt := range tests {
		input := antlr.NewInputStream(tt.input)
		lexer := parser.NewApexLexer(input)
		stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

		p := parser.NewApexParser(stream)
		p.RemoveErrorListeners()
		p.AddErrorListener(&testErrorListener{t: t})

		v := NewFormatVisitor(stream)
		out, ok := v.visitRule(p.MemberDeclaration()).(string)
		if !ok {
			t.Errorf("Unexpected result parsing apex")
		}
		if out != tt.output {
			t.Errorf("unexpected format.  expected:\n%s\ngot:\n%s\n", tt.output, out)
		}
		assertIdempotent(t, out, func(p *parser.ApexParser) antlr.RuleNode { return p.MemberDeclaration() })
	}
}

func TestCompilationUnit(t *testing.T) {
	if testing.Verbose() {
		log.SetLevel(log.TraceLevel)
		log.SetFormatter(&log.TextFormatter{
			DisableQuote: true,
		})
	}
	tests :=
		[]struct {
			input  string
			output string
		}{
			{
				`private class T1Exception extends Exception {}`,
				`private class T1Exception extends Exception {}`},
			{
				`public class MyClass { public static void noop() {}}`,
				`public class MyClass {
	public static void noop() {}
}`},
			{
				`public class MyClass {
	public void doit() {
		for (Integer i = 0; i < 10; i++) System.debug(i);
		if (condition) statement();
	}
}`,
				`public class MyClass {
	public void doit() {
		for (Integer i = 0; i < 10; i++) {
			System.debug(i);
		}
		if (condition) {
			statement();
		}
	}
}`},
			{
				`public class MyClass {
					@future (callout=true)
					public static void noop() {}
					@JsonAccess (serializable = 'samePackage'    deserializable = ’sameNamespace’)
					public class Serializable{}
				}`,
				`public class MyClass {
	@future(callout=true)
	public static void noop() {}
	@JsonAccess(serializable='samePackage' deserializable=’sameNamespace’)
	public class Serializable {}
}`},
			{
				`class TestClass {
  public void callit() {
    method1('foo', /* comment */ 'bar');
  }

  void method1(String param1, String param2){}
}`,
				`class TestClass {
	public void callit() {
		method1('foo', /* comment */ 'bar');
	}

	void method1(String param1, String param2) {}
}`,
			},
			{
				`public class MethodRecorder {
	static {
		reset();
	}
	/**
	 * Doc string
	 * line 2
	 */
	public static void m1() {
	}
}`,
				`public class MethodRecorder {
	static {
		reset();
	}
	/**
	 * Doc string
	 * line 2
	 */
	public static void m1() {}
}`,
			},
			{
				`public class MethodRecorder {

	/**
	 * Doc string after newline
	 * line 2
	 */
	public static void m2() {
	}
}`,
				`public class MethodRecorder {

	/**
	 * Doc string after newline
	 * line 2
	 */
	public static void m2() {}
}`,
			},
			{
				`public with sharing class Assert {
class InvalidArgumentException extends Exception {}


	private static void checkAssertion(Assertion e) {}

private class Assertion {
public String message;
}
			}`,
				`public with sharing class Assert {
	class InvalidArgumentException extends Exception {}

	private static void checkAssertion(Assertion e) {}

	private class Assertion {
		public String message;
	}
}`,
			},
			{
				`
public class Top {
	public class Inner {
		private String doot;

		public void doit() {
			System.assert(true);
		}
	}

	/* comment
	 */
	public String it;
}`,
				`public class Top {
	public class Inner {
		private String doot;

		public void doit() {
			System.assert(true);
		}
	}

	/* comment
	 */
	public String it;
}`,
			},
			{
				`class TestClass {
   List<String> vals = new List<String>{ 
   // test comment 1
   'val1', 'val2', 
   // test comment 2
   'val3'
   // test comment 3
    };
}`,
				`class TestClass {
	List<String> vals = new List<String>{
	// test comment 1
	'val1', 'val2',
	// test comment 2
	'val3'
	// test comment 3
	};
}`,
			},
			{
				`// Tests for Account triggers
@IsTest
public class A {
}`,
				`// Tests for Account triggers
@IsTest
public class A {}`,
			},
			{
				`@IsTest(testFor='ApexClass:Sample, ApexTrigger:SampleTrigger')
public class SampleTest {
}`,
				`@IsTest(testFor='ApexClass:Sample, ApexTrigger:SampleTrigger')
public class SampleTest {}`,
			},
			{
				`@IsTest(critical=true)
public class SampleTest {
}`,
				`@IsTest(critical=true)
public class SampleTest {}`,
			},
			{
				`class X {
	/*
	 * Property getters
	 **/
	/**
	 * @return the sid
	 **/
	public String getSid() {
		return this.getProperty(SID_PROPERTY);
	}
}`,
				`class X {
	/*
	 * Property getters
	 **/
	/**
	 * @return the sid
	 **/
	public String getSid() {
		return this.getProperty(SID_PROPERTY);
	}
}`,
			},
			{
				`class TestClass {
   List<String> vals = new List<String>{ 
	/* MULTI
	*/

   // test comment 2
   'val3'
    };
}`,
				`class TestClass {
	List<String> vals = new List<String>{
	/* MULTI
	*/

	// test comment 2
	'val3' };
}`,
			},
			{
				`class TestClass {
   List<String> vals = new List<String>{ 
	/* MULTI
	*/
   // test comment 1

   // test comment 2
   'val3'
    };
}`,
				`class TestClass {
	List<String> vals = new List<String>{
	/* MULTI
	*/
	// test comment 1

	// test comment 2
	'val3' };
}`,
			},
			{
				`class TestClass {
	public void go() {
	// Line Comment

	/* MULTI
	 *
	*/
	}
}`,
				`class TestClass {
	public void go() {
		// Line Comment

		/* MULTI
	 *
	*/
	}
}`,
			},
			{
				`public class TestClass {
	public void go() {
		// Line Comment

		/* MULTI
		 *
		*/
		return;
	}
}`,
				`public class TestClass {
	public void go() {
		// Line Comment

		/* MULTI
		 *
		*/
		return;
	}
}`,
			},
			{
				`public class TestClass {


}`,
				`public class TestClass {}`,
			},
			{
				` public class TestClass {
	public static void getInquiryMarketingOwners(Set<Id> inqIds,/**first**/
		Map<Id, Set<Id>> mapInqIdMarketingOwnerIds, /**second**/
		Set<Id> inquiryMarketingOwnerIds /**third**/) {
}
}`,
				`public class TestClass {
	public static void getInquiryMarketingOwners(
		Set<Id> inqIds,/**first**/
		Map<Id, Set<Id>> mapInqIdMarketingOwnerIds, /**second**/
		Set<Id> inquiryMarketingOwnerIds /**third**/) {}
}`,
			},
			{
				`public class TestClass {
	public void execute(Database.BatchableContext bc, Transaction__c[] scope, Map<Id, Set<Id>> ownersByInquiry) {
		Integer i = 0;
	}
}`,
				`public class TestClass {
	public void execute(
		Database.BatchableContext bc,
		Transaction__c[] scope,
		Map<Id, Set<Id>> ownersByInquiry) {
		Integer i = 0;
	}
}`,
			},
			{
				`public class TestClass {
	public void execute(Database.BatchableContext bc,
		Transaction__c[] scope, Map<Id, Set<Id>> ownersByInquiry // trailing comment
	) {
		Integer i = 0;
	}
}`,
				`public class TestClass {
	public void execute(
		Database.BatchableContext bc,
		Transaction__c[] scope,
		Map<Id, Set<Id>> ownersByInquiry // trailing comment
	) {
		Integer i = 0;
	}
}`,
			},
			{
				`public class TestClass {
	public static void myTest(Set<Id> ids) { // end of line comment
		List<Id> moreIds = new List<Id>();
	}
}`,
				`public class TestClass {
	public static void myTest(Set<Id> ids) { // end of line comment
		List<Id> moreIds = new List<Id>();
	}
}`,
			},
			{
				`public enum Required {NOT_REQUIRED, REQUIRED}`,
				`public enum Required { NOT_REQUIRED, REQUIRED }`,
			},
			{
				`public enum Required {
	// Comment 1
	NOT_REQUIRED,
	// Comment 2
	REQUIRED
}`,
				`public enum Required {
	// Comment 1
	NOT_REQUIRED,
	// Comment 2
	REQUIRED
}`,
			},
			{
				`public class TestClass {
	public enum Required {
		// Comment 1
		NOT_REQUIRED,
		// Comment 2
		REQUIRED
	}
}`,
				`public class TestClass {
	public enum Required {
		// Comment 1
		NOT_REQUIRED,
		// Comment 2
		REQUIRED
	}
}`,
			},
			{
				`public class TestClass {
	public enum DataAccess { LEGACY, USER_MODE, SYSTEM_MODE }
	public TestClass(DataAccess mode) {
		if (mode == DataAccess.SYSTEM_MODE) {
			System.debug('System mode');
		}
	}
}`,
				`public class TestClass {
	public enum DataAccess { LEGACY, USER_MODE, SYSTEM_MODE }
	public TestClass(DataAccess mode) {
		if (mode == DataAccess.SYSTEM_MODE) {
			System.debug('System mode');
		}
	}
}`,
			},
			// Test class with DML keyword method names (standard library pattern)
			{
				`global class IdeaStandardController {
global System.PageReference delete() { return null; }
global System.PageReference insert() { return null; }
}`,
				`global class IdeaStandardController {
	global System.PageReference delete() {
		return null;
	}
	global System.PageReference insert() {
		return null;
	}
}`,
			},
			{
				`public interface IDataOperations {
void delete();
void insert();
void update();
}`,
				`public interface IDataOperations {
	void delete();
	void insert();
	void update();
}`,
			},
			{
				`public class TestClass {
	public void methodWithOnlyComment() {
		// This is the only content in the method
	}
}`,
				`public class TestClass {
	public void methodWithOnlyComment() {
		// This is the only content in the method
	}
}`,
			},
			{
				`public class TestClass {
	public void methodWithOnlyMultilineComment() {
		/* This is the only content
		   in the method */
	}
}`,
				`public class TestClass {
	public void methodWithOnlyMultilineComment() {
		/* This is the only content
		   in the method */
	}
}`,
			},
			{
				`public class TestClass {
	public void processjobrequest() {
		/*
		Logger.info('LOCAL_DOMTL '+LOCAL_DOMTL);
		Logger.info('LOCAL_DOLAB '+LOCAL_DOLAB);
		Logger.info('LOCAL_DOODC '+LOCAL_DOODC);
		Map < String, Object>  jobparms = new   Map< String, Object>();
			jobparms.put('icjobset',icjobset);

		if(LOCAL_DOMTL){
			Logger.info('Reprice Material Job call');
			AbstractBatchJob job = new RepriceMaterial();
			job.doSetJobParms(jobparms);
			executeJob(job);
		}
		*/

	}
}`,
				`public class TestClass {
	public void processjobrequest() {
		/*
		Logger.info('LOCAL_DOMTL '+LOCAL_DOMTL);
		Logger.info('LOCAL_DOLAB '+LOCAL_DOLAB);
		Logger.info('LOCAL_DOODC '+LOCAL_DOODC);
		Map < String, Object>  jobparms = new   Map< String, Object>();
			jobparms.put('icjobset',icjobset);

		if(LOCAL_DOMTL){
			Logger.info('Reprice Material Job call');
			AbstractBatchJob job = new RepriceMaterial();
			job.doSetJobParms(jobparms);
			executeJob(job);
		}
		*/
	}
}`,
			},
		}
	dmp := diffmatchpatch.New()
	for i, tt := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {

			input := antlr.NewInputStream(tt.input)
			lexer := parser.NewApexLexer(input)
			stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

			p := parser.NewApexParser(stream)
			p.RemoveErrorListeners()
			p.AddErrorListener(&testErrorListener{t: t})

			v := NewFormatVisitor(stream)
			out, ok := v.visitRule(p.CompilationUnit()).(string)
			if !ok {
				t.Errorf("Unexpected result parsing apex")
			}
			out = removeExtraCommentIndentation(out)
			if out != tt.output {
				diffs := dmp.DiffMain(tt.output, out, false)
				t.Errorf("unexpected format.  expected:\n%q\ngot:\n%q\ndiff:\n%s\n", tt.output, out, dmp.DiffPrettyText(diffs))
			}
			assertIdempotent(t, out, func(p *parser.ApexParser) antlr.RuleNode { return p.CompilationUnit() })
		})
	}
}

// TestAnonymousUnit formats anonymous Apex, as in a .apex file or with
// --anonymous: the statements and member declarations of a script, written
// as they would be in a method body or a class. Go removes carriage returns
// from raw string literals, so inputs with CRLF line endings are built with
// strings.ReplaceAll.
func TestAnonymousUnit(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output string
	}{
		{
			name: "formats anonymous apex",
			input: `Integer i = 1;
// count
System.debug(i);
if (i > 0) { i++; }
public static void log(String s) { System.debug(s); }
private class Inner { Integer x; }
Integer p { get; set; }
`,
			output: `Integer i = 1;
// count
System.debug(i);
if (i > 0) {
	i++;
}
public static void log(String s) {
	System.debug(s);
}
private class Inner {
	Integer x;
}
Integer p {get; set;}
`,
		},
		{
			name: "formats declarations and queries in anonymous apex",
			input: `@IsTest
static void t() {}
List<Account> accs = [SELECT Id, Name, Industry, AnnualRevenue, NumberOfEmployees, BillingCity FROM Account WHERE Industry = :industry];
insert new Account(Name = 'x');
for (Account a : accs) { a.Name = a.Name + '!'; }
enum Color { RED, GREEN }
interface Shape { Decimal area(); }
`,
			output: `@IsTest
static void t() {}
List<Account> accs = [
	SELECT
		Id,
		Name,
		Industry,
		AnnualRevenue,
		NumberOfEmployees,
		BillingCity
	FROM
		Account
	WHERE
		Industry = :industry
];
insert new Account(Name = 'x');
for (Account a : accs) {
	a.Name = a.Name + '!';
}
enum Color { RED, GREEN }
interface Shape {
	Decimal area();
}
`,
		},
		{
			name: "leading, trailing, block and final comments",
			input: `// header comment


Integer i = 1;   // trailing


/* block */
System.debug(i);
// final comment
`,
			output: `// header comment
Integer i = 1; // trailing

/* block */
System.debug(i);
// final comment
`,
		},
		{
			name: "only a comment",
			input: `// only a comment
`,
			output: `// only a comment
`,
		},
		{
			name: "several blank lines become one",
			input: `System.debug(1);



System.debug(2);
`,
			output: `System.debug(1);

System.debug(2);
`,
		},
		{
			name: "indented statements start at the first column",
			input: `    Integer i = 1;
		System.debug(i);`,
			output: `Integer i = 1;
System.debug(i);
`,
		},
		{
			name: "CRLF line endings",
			input: strings.ReplaceAll(`System.debug(1);
System.debug(2);
`, "\n", "\r\n"),
			output: `System.debug(1);
System.debug(2);
`,
		},
		{
			name:  "no final newline",
			input: `System.debug(1);`,
			output: `System.debug(1);
`,
		},
		{
			name: "fields and properties with modifiers",
			input: `static Integer count=0;
private static final String NAME='x';
public Integer p { get; private set; }
Integer i=1;
@TestVisible private static Boolean flag;
`,
			output: `static Integer count = 0;
private static final String NAME = 'x';
public Integer p {
	get;
	private set;
}
Integer i = 1;
@TestVisible
private static Boolean flag;
`,
		},
		{
			name:   "empty input",
			input:  ``,
			output: ``,
		},
		{
			name: "blank lines",
			input: `

`,
			output: ``,
		},
		{
			name:   "whitespace and a CRLF line ending",
			input:  strings.ReplaceAll(" \t\n", "\n", "\r\n"),
			output: ``,
		},
	}
	dmp := diffmatchpatch.New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := NewFormatter("", strings.NewReader(tt.input)).SetAnonymous(true).Formatted()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out != tt.output {
				diffs := dmp.DiffMain(tt.output, out, false)
				t.Errorf("unexpected format.  expected:\n%q\ngot:\n%q\ndiff:\n%s\n", tt.output, out, dmp.DiffPrettyText(diffs))
			}
			again, err := NewFormatter("", strings.NewReader(out)).SetAnonymous(true).Formatted()
			if err != nil || again != out {
				t.Errorf("not idempotent: format(format(x)) != format(x)\nfirst:\n%q\nsecond:\n%q\n(%v)", out, again, err)
			}
		})
	}
}

func TestFormatterRemovesTrailingWhitespace(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output string
	}{
		{
			name: "removes_trailing_newlines",
			input: `public class Test {
	// Line comment
	public void method() {
		System.debug('test');
	}
}


`,
			output: `public class Test {
	// Line comment
	public void method() {
		System.debug('test');
	}
}
`,
		},
		{
			name: "removes_trailing_spaces_and_tabs",
			input: `public class Test {
	public void method() {}
}  	  
`,
			output: `public class Test {
	public void method() {}
}
`,
		},
		{
			name: "preserves_single_trailing_newline",
			input: `public class Test {
	public void method() {}
}
`,
			output: `public class Test {
	public void method() {}
}
`,
		},
		{
			name: "adds_trailing_newline_if_missing",
			input: `public class Test {
	public void method() {}
}`,
			output: `public class Test {
	public void method() {}
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := &Formatter{
				source: []byte(tt.input),
			}
			err := formatter.Format()
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}
			got := string(formatter.formatted)
			if got != tt.output {
				dmp := diffmatchpatch.New()
				diffs := dmp.DiffMain(tt.output, got, false)
				t.Errorf("unexpected format.\nexpected:\n%q\ngot:\n%q\ndiff:\n%s", tt.output, got, dmp.DiffPrettyText(diffs))
			}
		})
	}
}
