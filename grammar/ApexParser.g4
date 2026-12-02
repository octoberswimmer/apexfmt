/*
 [The "BSD licence"]
 Copyright (c) 2013 Terence Parr, Sam Harwell
 All rights reserved.

 Redistribution and use in source and binary forms, with or without
 modification, are permitted provided that the following conditions
 are met:
 1. Redistributions of source code must retain the above copyright
    notice, this list of conditions and the following disclaimer.
 2. Redistributions in binary form must reproduce the above copyright
    notice, this list of conditions and the following disclaimer in the
    documentation and/or other materials provided with the distribution.
 3. The name of the author may not be used to endorse or promote products
    derived from this software without specific prior written permission.

 THIS SOFTWARE IS PROVIDED BY THE AUTHOR ``AS IS'' AND ANY EXPRESS OR
 IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES
 OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED.
 IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY DIRECT, INDIRECT,
 INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT
 NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
 DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
 THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF
 THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/

/**
 *  An Apexcode grammar derived from Java 1.7 grammar for ANTLR v4.
 *  Uses ANTLR v4's left-recursive expression notation.
 *
 *  @maintainer: Andrey Gavrikov
 *
 *  You can test with
 *
 *  $ antlr4 ApexGrammar.g4
 *  $ javac *.java
 *  $ grun Apexcode compilationUnit *.cls
 */
parser grammar ApexParser;
options {tokenVocab=ApexLexer;}

// entry point for Apex trigger files
triggerUnit
    : TRIGGER id ON id LPAREN triggerCase (COMMA triggerCase)* RPAREN triggerBlock EOF
    ;

triggerCase
    : (BEFORE|AFTER) (INSERT|UPDATE|DELETE|UNDELETE)
    ;

// entry point for anonymous Apex, such as a script run with "sf apex run":
// statements and member declarations without an enclosing class
anonymousUnit
    : anonymousBlockMember* EOF
    ;

anonymousBlockMember
    : statement
    | modifier* anonymousMemberDeclaration
    ;

// the member declarations of a class except constructors, which anonymous
// Apex cannot declare
anonymousMemberDeclaration
    : methodDeclaration
    | fieldDeclaration
    | interfaceDeclaration
    | classDeclaration
    | enumDeclaration
    | propertyDeclaration
    ;

// entry point for Apex class files
compilationUnit
    : typeDeclaration EOF
   | triggerUnit
    ;

typeDeclaration
    : modifier* classDeclaration
    | modifier* enumDeclaration
    | modifier* interfaceDeclaration
    ;

classDeclaration
    : CLASS id
      (EXTENDS typeRef)?
      (IMPLEMENTS typeList)?
      classBody
    ;

enumDeclaration
    : ENUM id LBRACE enumConstants? RBRACE
    ;

enumConstants
  : id (COMMA id)*
    ;

interfaceDeclaration
    : INTERFACE id (EXTENDS typeList)? interfaceBody
    ;

typeList
    : typeRef (COMMA typeRef)*
    ;

classBody
    : LBRACE classBodyDeclaration* RBRACE
    ;

interfaceBody
    : LBRACE interfaceMethodDeclaration* RBRACE
    ;

classBodyDeclaration
    : SEMI
    | STATIC? block
    | modifier* memberDeclaration
    ;

/* Unify all annotation & modifiers so we can give better error messages */
modifier
    : annotation
    | GLOBAL
    | PUBLIC
    | PROTECTED
    | PRIVATE
    | TRANSIENT
    | STATIC
    | ABSTRACT
    | FINAL
    | WEBSERVICE
    | OVERRIDE
    | VIRTUAL
    | TESTMETHOD
    | WITH SHARING
    | WITHOUT SHARING
    | INHERITED SHARING
    ;

memberDeclaration
    : methodDeclaration
    | fieldDeclaration
    | constructorDeclaration
    | interfaceDeclaration
    | classDeclaration
    | enumDeclaration
    | propertyDeclaration
    ;

/* We use rule this even for void methods which cannot have [] after parameters.
   This simplifies grammar and we can consider void to be a type, which
   renders the [] matching as a context-sensitive issue or a semantic check
   for invalid return type after parsing.
 */


methodDeclaration
    : (typeRef|VOID) methodId formalParameters
      (   block
      |   SEMI
      )
    ;

constructorDeclaration
    : qualifiedName formalParameters block
    ;

fieldDeclaration
    : typeRef variableDeclarators SEMI
    ;

propertyDeclaration
    : typeRef id LBRACE propertyBlock* RBRACE
    ;

interfaceMethodDeclaration
    : modifier* (typeRef|VOID) methodId formalParameters SEMI
    ;

variableDeclarators
    : variableDeclarator (COMMA variableDeclarator)*
    ;

variableDeclarator
    : id (ASSIGN expression)?
    ;

arrayInitializer
    : LBRACE (expression (COMMA expression)* trailingComma? )? RBRACE
    ;

typeRef
    : typeName (DOT typeName)* arraySubscripts
    ;

// instanceof is the one place a type is followed by expression operators.
// Routing it through typeRef would put LT into the follow set of typeName,
// so the "typeArguments?" decision in typeName could not tell "Foo<" apart
// from a comparison without looking far ahead on every type name it parses.
// These rules have the same shape as typeRef and typeName but are used only
// here, so only they carry that follow set.
instanceOfTypeRef
    : instanceOfTypeName (DOT instanceOfTypeName)* arraySubscripts
    ;

instanceOfTypeName
    : LIST typeArguments?
    | SET typeArguments?
    | MAP typeArguments?
    | id typeArguments?
    ;

arraySubscripts
    : (LBRACK RBRACK)*
    ;

typeName
    : LIST typeArguments?
    | SET typeArguments?
    | MAP typeArguments?
    | id typeArguments?
    ;

typeArguments
    : LT typeList GT
    ;

formalParameters
    : LPAREN formalParameterList? RPAREN
    ;

formalParameterList
    : formalParameter (COMMA formalParameter)*
    ;

formalParameter
    : modifier* typeRef id
    ;

qualifiedName
    : id (DOT id)*
    ;

literal
    : IntegerLiteral
    | LongLiteral
    | NumberLiteral
    | StringLiteral
    | TextBlockLiteral
    | BooleanLiteral
    | NULL
    ;

// ANNOTATIONS

annotation
    : ATSIGN qualifiedName ( LPAREN ( elementValuePairs | elementValue )? RPAREN )?
    ;

elementValuePairs
    : elementValuePair (delimitedElementValuePair)*
    ;

delimitedElementValuePair
    : COMMA? elementValuePair
    ;

elementValuePair
    : id ASSIGN elementValue
    ;

elementValue
    : expression
    | annotation
    | elementValueArrayInitializer
    ;

elementValueArrayInitializer
    : LBRACE (elementValue (COMMA elementValue)*)? trailingComma? RBRACE
    ;

trailingComma
    : COMMA
    ;

// STATEMENTS / BLOCKS

triggerBlock
    : LBRACE triggerStatement* RBRACE
   ;

triggerStatement
    : statement
    | blockMemberDeclaration
    ;

block
    : LBRACE statement* RBRACE
    ;

localVariableDeclarationStatement
    : localVariableDeclaration SEMI
    ;

localVariableDeclaration
    : modifier* typeRef variableDeclarators
    ;

statement
    : block
    | ifStatement
    | switchStatement
    | forStatement
    | whileStatement
    | doWhileStatement
    | tryStatement
    | returnStatement
    | throwStatement
    | breakStatement
    | continueStatement
    | insertStatement
    | updateStatement
    | deleteStatement
    | undeleteStatement
    | upsertStatement
    | mergeStatement
    | runAsStatement
    | localVariableDeclarationStatement
    | expressionStatement
    ;

blockMemberDeclaration
    : modifier* memberDeclaration;

ifStatement
    : IF parExpression statement (ELSE statement)?
    ;

switchStatement
    : SWITCH ON expression LBRACE whenControl+ RBRACE
    ;

whenControl
    : WHEN whenValue block
    ;

whenValue
    : ELSE
    | whenLiteral (COMMA whenLiteral)*
    | id id
    | typeRef id
    ;

whenLiteral
    : (SUB|ADD)* IntegerLiteral
    | (SUB|ADD)* LongLiteral
    | StringLiteral
    | TextBlockLiteral
    | NULL
    | qualifiedName
    // Salesforce tolerates paren pairs around each literal,
    // although this is not explicitly documented.
    | LPAREN whenLiteral RPAREN
    ;

forStatement
    : FOR LPAREN forControl RPAREN (statement | SEMI)
    ;

whileStatement
    : WHILE parExpression (statement | SEMI)
    ;

doWhileStatement
    : DO statement WHILE parExpression SEMI
    ;

tryStatement
    : TRY block (catchClause+ finallyBlock? | finallyBlock)
    ;

returnStatement
    : RETURN expression? SEMI
    ;

throwStatement
    : THROW expression SEMI
    ;

breakStatement
    : BREAK SEMI
    ;

continueStatement
    : CONTINUE SEMI
    ;

insertStatement
    : INSERT (AS (SYSTEM | USER))? expression SEMI
    ;

updateStatement
    : UPDATE (AS (SYSTEM | USER))? expression SEMI
    ;

deleteStatement
    : DELETE (AS (SYSTEM | USER))? expression SEMI
    ;

undeleteStatement
    : UNDELETE (AS (SYSTEM | USER))? expression SEMI
    ;

upsertStatement
    : UPSERT (AS (SYSTEM | USER))? expression qualifiedName? SEMI
    ;

mergeStatement
    : MERGE (AS (SYSTEM | USER))? expression expression SEMI
    ;

runAsStatement
    : SYSTEMRUNAS LPAREN expressionList? RPAREN block
    ;

expressionStatement
    : expression SEMI
    ;

propertyBlock
    : modifier* (getter | setter)
    ;

getter
    : GET (SEMI | block)
    ;

setter
    : SET (SEMI | block)
    ;

catchClause
    : CATCH LPAREN modifier* qualifiedName id RPAREN block
    ;

finallyBlock
    : FINALLY block
    ;

forControl
    : enhancedForControl
    | forInit? SEMI expression? SEMI forUpdate?
    ;

forInit
    : localVariableDeclaration
    | expressionList
    ;

enhancedForControl
    : typeRef id COLON expression
    ;

forUpdate
    : expressionList
    ;

// EXPRESSIONS

parExpression
    : LPAREN expression RPAREN
    ;

expressionList
    : expression (COMMA expression)*
    ;

// methodCall is listed before primary on purpose. mergeStatement places two
// expressions side by side, so every token that can start an expression,
// including LPAREN, can follow an expression. With SLL prediction the parser
// therefore cannot tell "name (" apart as a method call or an identifier
// followed by another expression, and resolves the conflict to the first
// listed alternative. Listing methodCall first makes that choice right for
// every statement except a merge whose target is followed by a parenthesized
// expression, which the LL fallback still parses.
expression
    : methodCall                                                                                      # methodCallExpression
    | primary                                                                                         # primaryExpression
    | expression (DOT | QUESTIONDOT)
        ( dotMethodCall
        | anyId
        )                                                                                             # dotExpression
    | expression LBRACK expression RBRACK                                                             # arrayExpression
    | NEW creator                                                                                     # newInstanceExpression
    | LPAREN typeRef RPAREN expression                                                                # castExpression
    | LPAREN expression RPAREN                                                                        # subExpression
    | expression (INC | DEC)                                                                          # postOpExpression
    | (ADD|SUB|INC|DEC) expression                                                                    # preOpExpression
    | (TILDE|BANG) expression                                                                         # negExpression
    | expression (MUL|DIV|MOD) expression                                                             # arth1Expression
    | expression (ADD|SUB) expression                                                                 # arth2Expression
    | expression (LT LT | GT GT GT | GT GT) expression                                                # bitExpression
    | expression (GT | LT) ASSIGN? expression                                                         # cmpExpression
    | expression INSTANCEOF instanceOfTypeRef                                                         # instanceOfExpression
    | expression (TRIPLEEQUAL | TRIPLENOTEQUAL | EQUAL | NOTEQUAL | LESSANDGREATER ) expression       # equalityExpression
    | expression BITAND expression                                                                    # bitAndExpression
    | expression CARET expression                                                                     # bitNotExpression
    | expression BITOR expression                                                                     # bitOrExpression
    | expression AND expression                                                                       # logAndExpression
    | expression OR expression                                                                        # logOrExpression
    | expression COAL expression                                                                      # coalExpression
    | <assoc=right> expression QUESTION expression COLON expression                                   # condExpression
    | <assoc=right> expression
      (   ASSIGN
      |   ADD_ASSIGN
      |   SUB_ASSIGN
      |   MUL_ASSIGN
      |   DIV_ASSIGN
      |   AND_ASSIGN
      |   OR_ASSIGN
      |   XOR_ASSIGN
      |   RSHIFT_ASSIGN
      |   URSHIFT_ASSIGN
      |   LSHIFT_ASSIGN
      |   MOD_ASSIGN
      )
      expression                                                                                     # assignExpression
    ;

primary
    : THIS                                                                                           # thisPrimary
    | SUPER                                                                                          # superPrimary
    | literal                                                                                        # literalPrimary
    | typeRef DOT CLASS                                                                              # typeRefPrimary
    | id                                                                                             # idPrimary
    | soqlLiteral                                                                                    # soqlPrimary
    | soslLiteral                                                                                    # soslPrimary
    ;

methodCall
    : id LPAREN expressionList? RPAREN
    | THIS LPAREN expressionList? RPAREN
    | SUPER LPAREN expressionList? RPAREN
    ;

dotMethodCall
    : anyId LPAREN expressionList? RPAREN
    ;

creator
    :  createdName (noRest | classCreatorRest | arrayCreatorRest | mapCreatorRest | setCreatorRest)
    ;

createdName
    : idCreatedNamePair (DOT idCreatedNamePair)*
    ;

idCreatedNamePair
    : anyId (LT typeList GT)?
    ;

noRest
    : LBRACE RBRACE
    ;

classCreatorRest
    : arguments
    ;

arrayCreatorRest
    : LBRACK expression RBRACK
    | (LBRACK RBRACK)+ arrayInitializer?
    ;

mapCreatorRest
    : LBRACE mapCreatorRestPair (COMMA mapCreatorRestPair )* RBRACE
    ;

mapCreatorRestPair
    : expression MAPTO expression
    ;

setCreatorRest
  : LBRACE expression (COMMA ( expression ))* RBRACE
  ;

arguments
    : LPAREN expressionList? RPAREN
    ;

// SOQL

soqlLiteral
    : LBRACK query RBRACK
    ;

query
    : SELECT selectList
        FROM fromNameList
        usingScope?
        whereClause?
        withClause?
        groupByClause?
        orderByClause?
        limitClause?
        offsetClause?
        forClauses
        (UPDATE updateList)?
        setOptionsClause?
        allRowsClause?
        ;

subQuery
    : SELECT subFieldList
        FROM fromNameList
        whereClause?
        orderByClause?
        limitClause?
        forClauses
        (UPDATE updateList)?
        ;

selectList
    : selectEntry (COMMA selectEntry)*;

selectEntry
    : fieldName soqlSelectAlias?
    | soqlFunction soqlSelectAlias?
    | LPAREN subQuery RPAREN soqlSelectAlias?
    | typeOf
    ;

fieldName
    : soqlId (DOT soqlId)*;

fromNameList
    : fieldNameAlias (COMMA fieldNameAlias)*;

fieldNameAlias
    : fieldName soqlSelectAlias?
    ;

subFieldList
    : subFieldEntry (COMMA subFieldEntry)*;

subFieldEntry
    : fieldName soqlSelectAlias?
    | soqlFunction soqlSelectAlias?
    | LPAREN subQuery RPAREN soqlSelectAlias?
    | typeOf
    ;

soqlFieldsParameter
    : ALL
    | CUSTOM
    | STANDARD;

soqlFunction
    : AVG LPAREN fieldName RPAREN
    | COUNT LPAREN RPAREN
    | COUNT LPAREN fieldName RPAREN
    | COUNT_DISTINCT LPAREN fieldName RPAREN
    | MIN LPAREN fieldName RPAREN
    | MAX LPAREN fieldName RPAREN
    | SUM LPAREN fieldName RPAREN
    | TOLABEL LPAREN fieldName RPAREN
    | FORMAT LPAREN ( fieldName | soqlFunction ) RPAREN
    | FORMULA LPAREN StringLiteral RPAREN
    | CALENDAR_MONTH LPAREN dateFieldName RPAREN
    | CALENDAR_QUARTER LPAREN dateFieldName RPAREN
    | CALENDAR_YEAR LPAREN dateFieldName RPAREN
    | DAY_IN_MONTH LPAREN dateFieldName RPAREN
    | DAY_IN_WEEK LPAREN dateFieldName RPAREN
    | DAY_IN_YEAR LPAREN dateFieldName RPAREN
    | DAY_ONLY LPAREN dateFieldName RPAREN
    | FISCAL_MONTH LPAREN dateFieldName RPAREN
    | FISCAL_QUARTER LPAREN dateFieldName RPAREN
    | FISCAL_YEAR LPAREN dateFieldName RPAREN
    | HOUR_IN_DAY LPAREN dateFieldName RPAREN
    | WEEK_IN_MONTH LPAREN dateFieldName RPAREN
    | WEEK_IN_YEAR LPAREN dateFieldName RPAREN
    | FIELDS LPAREN soqlFieldsParameter RPAREN
    | DISTANCE LPAREN locationValue COMMA locationValue COMMA (StringLiteral | TextBlockLiteral) RPAREN
    | GROUPING LPAREN fieldName RPAREN
    | CONVERT_CURRENCY LPAREN fieldName RPAREN
    ;

 dateFieldName
    : CONVERT_TIMEZONE LPAREN fieldName RPAREN
    | fieldName
    ;

locationValue
    : fieldName
    | boundExpression
    | GEOLOCATION LPAREN coordinateValue COMMA coordinateValue  RPAREN
    ;

coordinateValue
    : signedNumber
    | boundExpression
    ;

typeOf
    : TYPEOF fieldName whenClause+ elseClause? END;

whenClause
    : WHEN fieldName THEN fieldNameList;

elseClause
    : ELSE fieldNameList;

fieldNameList
    : fieldName (COMMA fieldName)*;

usingScope
    : USING SCOPE soqlId;

whereClause
    : WHERE logicalExpression;

logicalExpression
    : conditionalExpression (SOQLAND conditionalExpression)*
    | conditionalExpression (SOQLOR conditionalExpression)*
    | NOT conditionalExpression;

conditionalExpression
    : LPAREN logicalExpression RPAREN
    | fieldExpression;

fieldExpression
    : fieldName comparisonOperator value
    | soqlFunction comparisonOperator value;

comparisonOperator
    : ASSIGN | NOTEQUAL | LT | GT | LT ASSIGN | GT ASSIGN | LESSANDGREATER | LIKE | IN | NOT IN | INCLUDES | EXCLUDES;

value
    : NULL                   # nullValue
    | BooleanLiteral         # booleanLiteralValue
    | signedNumber           # signedNumberValue
    | StringLiteral          # stringLiteralValue
    | TextBlockLiteral       # textBlockLiteralValue
    | DateLiteral            # dateLiteralValue
    | TimeLiteral            # timeLiteralValue
    | DateTimeLiteral        # dateTimeLiteralValue
    | dateFormula            # dateFormulaValue
    | currencyValue          # currencyValueValue
    | LPAREN subQuery RPAREN # subQueryValue
    | valueList              # valueListValue
    | boundExpression        # boundExpressionValue
    ;

valueList
    : LPAREN value (COMMA value)* RPAREN;

currencyValue
    : IntegralCurrencyLiteral (DOT IntegerLiteral?)?
    ;

// TODO: NumberLiteral has trailing [dD]?, SOQL does not support this but a fix would need wider changes
signedNumber
    : (ADD | SUB)? (IntegerLiteral | NumberLiteral);

withClause
    : WITH DATA CATEGORY filteringExpression
    | WITH SECURITY_ENFORCED
    | WITH USER_MODE
    | WITH SYSTEM_MODE
    | WITH RECORDVISIBILITYCONTEXT LPAREN recordVisibilityContextParam (COMMA recordVisibilityContextParam)* RPAREN
    | WITH logicalExpression;

recordVisibilityContextParam
    : MAXDESCRIPTORPERRECORD ASSIGN IntegerLiteral
    | SUPPORTSDOMAINS ASSIGN BooleanLiteral
    | SUPPORTSDELEGATES ASSIGN BooleanLiteral
    ;

filteringExpression
    : dataCategorySelection (SOQLAND dataCategorySelection)*;

dataCategorySelection
    : soqlId filteringSelector dataCategoryName;

dataCategoryName
    : soqlId
    | LPAREN soqlId (COMMA soqlId)* RPAREN;

filteringSelector
    : AT | ABOVE | BELOW | ABOVE_OR_BELOW;

groupByClause
    : GROUP BY selectList (HAVING logicalExpression)?
    | GROUP BY ROLLUP LPAREN groupByField (COMMA groupByField)* RPAREN (HAVING logicalExpression)?
    | GROUP BY CUBE LPAREN groupByField (COMMA groupByField)* RPAREN (HAVING logicalExpression)?;

groupByField
    : soqlFunction
    | fieldName;

orderByClause
    : ORDER BY fieldOrderList;

fieldOrderList
    : fieldOrder (COMMA fieldOrder)*;

fieldOrder
    : fieldName (ASC | DESC)? (NULLS (FIRST|LAST))?
    | soqlFunction (ASC | DESC)? (NULLS (FIRST|LAST))?;

limitClause
    : LIMIT IntegerLiteral
    | LIMIT boundExpression;

offsetClause
    : OFFSET IntegerLiteral
    | OFFSET boundExpression;

// ALL ROWS is the last clause: Salesforce reads it after FOR VIEW, FOR
// REFERENCE, UPDATE TRACKING and SET OPTIONS, and rejects any clause after it.
allRowsClause
    : ALL ROWS;

setOptionsClause
    : SET OPTIONS boundExpression;

forClauses
    : (forClause)*;

forClause
    : FOR (VIEW | UPDATE | REFERENCE);

boundExpression
    : COLON expression;

dateFormula
    : YESTERDAY
    | TODAY
    | TOMORROW
    | LAST_WEEK
    | THIS_WEEK
    | NEXT_WEEK
    | LAST_MONTH
    | THIS_MONTH
    | NEXT_MONTH
    | LAST_90_DAYS
    | NEXT_90_DAYS
    | LAST_N_DAYS COLON signedInteger
    | NEXT_N_DAYS COLON signedInteger
    | NEXT_N_WEEKS COLON signedInteger
    | LAST_N_WEEKS COLON signedInteger
    | NEXT_N_MONTHS COLON signedInteger
    | LAST_N_MONTHS COLON signedInteger
    | N_DAYS_AGO COLON signedInteger
    | N_WEEKS_AGO COLON signedInteger
    | N_MONTHS_AGO COLON signedInteger
    | N_QUARTERS_AGO COLON signedInteger
    | N_FISCAL_QUARTERS_AGO COLON signedInteger
    | N_YEARS_AGO COLON signedInteger
    | N_FISCAL_YEARS_AGO COLON signedInteger
    | THIS_QUARTER
    | LAST_QUARTER
    | NEXT_QUARTER
    | NEXT_N_QUARTERS COLON signedInteger
    | LAST_N_QUARTERS COLON signedInteger
    | THIS_YEAR
    | LAST_YEAR
    | NEXT_YEAR
    | NEXT_N_YEARS COLON signedInteger
    | LAST_N_YEARS COLON signedInteger
    | THIS_FISCAL_QUARTER
    | LAST_FISCAL_QUARTER
    | NEXT_FISCAL_QUARTER
    | NEXT_N_FISCAL_QUARTERS COLON signedInteger
    | LAST_N_FISCAL_QUARTERS COLON signedInteger
    | THIS_FISCAL_YEAR
    | LAST_FISCAL_YEAR
    | NEXT_FISCAL_YEAR
    | NEXT_N_FISCAL_YEARS COLON signedInteger
    | LAST_N_FISCAL_YEARS COLON signedInteger
    ;

signedInteger
    : (ADD | SUB)? IntegerLiteral;

soqlId
    : id;

// Restricted identifier for SOQL field aliases. Only includes keywords that
// Salesforce actually allows as aliases.
soqlSelectAlias
    : Identifier
    | IntegralCurrencyLiteral
    // Apex keywords allowed as aliases
    | INHERITED
    | SWITCH
    | SYSTEM
    | USER
    | VOID
    | WHEN
    // SOQL keywords allowed as aliases
    | SCOPE
    | ORDER
    | SOQLAND
    | SOQLOR
    | AVG
    | COUNT_DISTINCT
    | MIN
    | MAX
    | SUM
    | TYPEOF
    | END
    | THEN
    | ALL
    | ROWS
    | VIEW
    | TOLABEL
    | OFFSET
    | DATA
    | CATEGORY
    | AT
    | ABOVE
    | BELOW
    | ABOVE_OR_BELOW
    | SECURITY_ENFORCED
    | REFERENCE
    | FORMAT
    | FORMULA
    | TRACKING
    | VIEWSTAT
    | STANDARD
    | CUSTOM
    | DISTANCE
    | GEOLOCATION
    | GROUPING
    // Date functions
    | CALENDAR_MONTH
    | CALENDAR_QUARTER
    | CALENDAR_YEAR
    | DAY_IN_MONTH
    | DAY_IN_WEEK
    | DAY_IN_YEAR
    | DAY_ONLY
    | FISCAL_MONTH
    | FISCAL_QUARTER
    | FISCAL_YEAR
    | HOUR_IN_DAY
    | WEEK_IN_MONTH
    | WEEK_IN_YEAR
    // Date literals
    | YESTERDAY
    | TODAY
    | TOMORROW
    | LAST_WEEK
    | THIS_WEEK
    | NEXT_WEEK
    | LAST_MONTH
    | THIS_MONTH
    | NEXT_MONTH
    | THIS_QUARTER
    | LAST_QUARTER
    | NEXT_QUARTER
    | THIS_YEAR
    | LAST_YEAR
    | NEXT_YEAR
    // SOSL keywords allowed as aliases
    | EMAIL
    | NAME
    | PHONE
    | SIDEBAR
    | METADATA
    | DIVISION
    ;

// SOSL
soslLiteral
    : FindLiteral soslClauses RBRACK
    | LBRACK FIND boundExpression soslClauses RBRACK
    ;

soslLiteralAlt
    : FindLiteralAlt soslClauses RBRACK
    ;

soslClauses
    : inSearchGroup?
      returningFieldSpecList?
      withDivisionAssign?
      withDataCategory?
      withSnippet?
      withHighlight?
      withSpellCorrection?
      withNetworkIn?
      withNetworkAssign?
      withPricebookIdAssign?
      withMetadataAssign?
      withModeClause?
      limitClause?
      updateListClause?
    ;

inSearchGroup
    : IN searchGroup
    ;

returningFieldSpecList
    : RETURNING fieldSpecList
    ;

withDivisionAssign
    : WITH DIVISION ASSIGN (StringLiteral | TextBlockLiteral | boundExpression)
    ;

withDataCategory
    : WITH DATA CATEGORY filteringExpression
    ;

withSnippet
    : WITH SNIPPET (LPAREN TARGET_LENGTH ASSIGN IntegerLiteral RPAREN)?
    ;

withHighlight
    : WITH HIGHLIGHT
    ;

withSpellCorrection
    : WITH SPELL_CORRECTION (ASSIGN (BooleanLiteral | boundExpression))?
    ;

withNetworkIn
    : WITH NETWORK IN LPAREN networkList RPAREN
    ;

withNetworkAssign
    : WITH NETWORK ASSIGN (StringLiteral | TextBlockLiteral)
    ;

withPricebookIdAssign
    : WITH PRICEBOOKID ASSIGN (StringLiteral | TextBlockLiteral)
    ;

withMetadataAssign
    : WITH METADATA ASSIGN (StringLiteral | TextBlockLiteral)
    ;

withModeClause
    : WITH USER_MODE
    | WITH SYSTEM_MODE
    ;

updateListClause
    : UPDATE updateList
    ;

searchGroup
    : (ALL|EMAIL|NAME|PHONE|SIDEBAR) FIELDS
    ;

fieldSpecList
    : fieldSpec (COMMA fieldSpecList)*
    ;

fieldSpec
    : soslId (fieldSpecClauses)?
    ;

fieldSpecClauses
    : LPAREN fieldList
        (WHERE logicalExpression)?
        (USING LISTVIEW ASSIGN soslId)?
        (ORDER BY fieldOrderList)?
        limitClause?
        offsetClause?
        RPAREN;

fieldList
    : soslId (COMMA fieldList)*
    | TOLABEL LPAREN soslId RPAREN (COMMA fieldList)*
    | CONVERT_CURRENCY LPAREN soslId RPAREN (COMMA fieldList)*
    | FORMAT LPAREN (soslId | soqlFunction) RPAREN (COMMA fieldList)*
    ;

updateList
    : updateType (COMMA updateList)?
    ;

updateType
    : TRACKING | VIEWSTAT;

networkList
    : (StringLiteral | TextBlockLiteral) (COMMA networkList)?
    ;

soslId
    : id (DOT soslId)*;

// Identifiers

// Some keywords can be used as general identifiers, this is likely an over simplification of the actual
// rules but divining them from playing with Apex is very difficult. We could let any be used but that
// can significantly impact the parser performance by creating ambiguities.
id
    : Identifier
    | AFTER
    | BEFORE
    | GET
    | INHERITED
    | INSTANCEOF
    | SET
    | SHARING
    | SWITCH
    | SYSTEM
    | TRANSIENT
    | TRIGGER
    | USER
    | VOID
    | WHEN
    | WITH
    | WITHOUT
    // SOQL Values
    | IntegralCurrencyLiteral
    // SOQL Specific Keywords
    | SELECT
    | COUNT
    | FROM
    | AS
    | USING
    | SCOPE
    | WHERE
    | ORDER
    | BY
    | LIMIT
    | SOQLAND
    | SOQLOR
    | NOT
    | AVG
    | COUNT_DISTINCT
    | MIN
    | MAX
    | SUM
    | TYPEOF
    | END
    | THEN
    | LIKE
    | IN
    | INCLUDES
    | EXCLUDES
    | ASC
    | DESC
    | NULLS
    | FIRST
    | LAST
    | GROUP
    | ALL
    | ROWS
    | VIEW
    | HAVING
    | ROLLUP
    | TOLABEL
    | OFFSET
    | DATA
    | CATEGORY
    | AT
    | ABOVE
    | BELOW
    | ABOVE_OR_BELOW
    | SECURITY_ENFORCED
    | RECORDVISIBILITYCONTEXT
    | MAXDESCRIPTORPERRECORD
    | SUPPORTSDOMAINS
    | SUPPORTSDELEGATES
    | OPTIONS
    | USER_MODE
    | SYSTEM_MODE
    | REFERENCE
    | CUBE
    | FORMAT
    | FORMULA
    | TRACKING
    | VIEWSTAT
    | STANDARD
    | CUSTOM
    | DISTANCE
    | GEOLOCATION
    | GROUPING
    | CONVERT_CURRENCY
    // SOQL date functions
    | CALENDAR_MONTH
    | CALENDAR_QUARTER
    | CALENDAR_YEAR
    | DAY_IN_MONTH
    | DAY_IN_WEEK
    | DAY_IN_YEAR
    | DAY_ONLY
    | FISCAL_MONTH
    | FISCAL_QUARTER
    | FISCAL_YEAR
    | HOUR_IN_DAY
    | WEEK_IN_MONTH
    | WEEK_IN_YEAR
    | CONVERT_TIMEZONE
    // SOQL date formulas
    | YESTERDAY
    | TODAY
    | TOMORROW
    | LAST_WEEK
    | THIS_WEEK
    | NEXT_WEEK
    | LAST_MONTH
    | THIS_MONTH
    | NEXT_MONTH
    | LAST_90_DAYS
    | NEXT_90_DAYS
    | LAST_N_DAYS
    | NEXT_N_DAYS
    | NEXT_N_WEEKS
    | LAST_N_WEEKS
    | NEXT_N_MONTHS
    | LAST_N_MONTHS
    | N_DAYS_AGO
    | N_WEEKS_AGO
    | N_MONTHS_AGO
    | N_QUARTERS_AGO
    | N_FISCAL_QUARTERS_AGO
    | N_YEARS_AGO
    | N_FISCAL_YEARS_AGO
    | THIS_QUARTER
    | LAST_QUARTER
    | NEXT_QUARTER
    | NEXT_N_QUARTERS
    | LAST_N_QUARTERS
    | THIS_YEAR
    | LAST_YEAR
    | NEXT_YEAR
    | NEXT_N_YEARS
    | LAST_N_YEARS
    | THIS_FISCAL_QUARTER
    | LAST_FISCAL_QUARTER
    | NEXT_FISCAL_QUARTER
    | NEXT_N_FISCAL_QUARTERS
    | LAST_N_FISCAL_QUARTERS
    | THIS_FISCAL_YEAR
    | LAST_FISCAL_YEAR
    | NEXT_FISCAL_YEAR
    | NEXT_N_FISCAL_YEARS
    | LAST_N_FISCAL_YEARS
    // SOSL Keywords
    | FIND
    | EMAIL
    | NAME
    | PHONE
    | SIDEBAR
    | FIELDS
    | METADATA
    | PRICEBOOKID
    | NETWORK
    | SNIPPET
    | HIGHLIGHT
    | SPELL_CORRECTION
    | TARGET_LENGTH
    | DIVISION
    | RETURNING
    | LISTVIEW
    ;

// Method names can include DML keywords, though only Salesforce internal classes use them.
// We allow them in the grammar to support parsing standard library files like IdeaStandardController.
// The type checker validates that user code doesn't use these reserved keywords as method names.
methodId
    : id
    | DELETE
    | INSERT
    | MERGE
    | UNDELETE
    | UPDATE
    | UPSERT
    ;

// In dot expressions we can use a wider set of identifiers, including keywords.
// VOID is included because a method or field may be named void and is then
// referenced as obj.void(...) or Cls.void.
anyId
    : Identifier
    // Apex Keywords
    | ABSTRACT
    | AFTER
    | BEFORE
    | BREAK
    | CATCH
    | CLASS
    | CONTINUE
    | DELETE
    | DO
    | ELSE
    | ENUM
    | EXTENDS
    | FINAL
    | FINALLY
    | FOR
    | GET
    | GLOBAL
    | IF
    | IMPLEMENTS
    | INHERITED
    | INSERT
    | INSTANCEOF
    | INTERFACE
    | LIST
    | MAP
    | MERGE
    | NEW
    | NULL
    | ON
    | OVERRIDE
    | PRIVATE
    | PROTECTED
    | PUBLIC
    | RETURN
    | SET
    | SHARING
    | STATIC
    | SUPER
    | SWITCH
    | SYSTEM
    | TESTMETHOD
    | THIS
    | THROW
    | TRANSIENT
    | TRIGGER
    | TRY
    | UNDELETE
    | UPDATE
    | USER
    | UPSERT
    | VIRTUAL
    | VOID
    | WEBSERVICE
    | WHEN
    | WHILE
    | WITH
    | WITHOUT
    // SOQL Values
    | IntegralCurrencyLiteral
    // SOQL Specific Keywords
    | SELECT
    | COUNT
    | FROM
    | AS
    | USING
    | SCOPE
    | WHERE
    | ORDER
    | BY
    | LIMIT
    | SOQLAND
    | SOQLOR
    | NOT
    | AVG
    | COUNT_DISTINCT
    | MIN
    | MAX
    | SUM
    | TYPEOF
    | END
    | THEN
    | LIKE
    | IN
    | INCLUDES
    | EXCLUDES
    | ASC
    | DESC
    | NULLS
    | FIRST
    | LAST
    | GROUP
    | ALL
    | ROWS
    | VIEW
    | HAVING
    | ROLLUP
    | TOLABEL
    | OFFSET
    | DATA
    | CATEGORY
    | AT
    | ABOVE
    | BELOW
    | ABOVE_OR_BELOW
    | SECURITY_ENFORCED
    | RECORDVISIBILITYCONTEXT
    | MAXDESCRIPTORPERRECORD
    | SUPPORTSDOMAINS
    | SUPPORTSDELEGATES
    | OPTIONS
    | USER_MODE
    | SYSTEM_MODE
    | REFERENCE
    | CUBE
    | FORMAT
    | FORMULA
    | TRACKING
    | VIEWSTAT
    | STANDARD
    | CUSTOM
    | DISTANCE
    | GEOLOCATION
    | GROUPING
    | CONVERT_CURRENCY
    // SOQL date functions
    | CALENDAR_MONTH
    | CALENDAR_QUARTER
    | CALENDAR_YEAR
    | DAY_IN_MONTH
    | DAY_IN_WEEK
    | DAY_IN_YEAR
    | DAY_ONLY
    | FISCAL_MONTH
    | FISCAL_QUARTER
    | FISCAL_YEAR
    | HOUR_IN_DAY
    | WEEK_IN_MONTH
    | WEEK_IN_YEAR
    | CONVERT_TIMEZONE
    // SOQL date formulas
    | YESTERDAY
    | TODAY
    | TOMORROW
    | LAST_WEEK
    | THIS_WEEK
    | NEXT_WEEK
    | LAST_MONTH
    | THIS_MONTH
    | NEXT_MONTH
    | LAST_90_DAYS
    | NEXT_90_DAYS
    | LAST_N_DAYS
    | NEXT_N_DAYS
    | NEXT_N_WEEKS
    | LAST_N_WEEKS
    | NEXT_N_MONTHS
    | LAST_N_MONTHS
    | N_DAYS_AGO
    | N_WEEKS_AGO
    | N_MONTHS_AGO
    | N_QUARTERS_AGO
    | N_FISCAL_QUARTERS_AGO
    | N_YEARS_AGO
    | N_FISCAL_YEARS_AGO
    | THIS_QUARTER
    | LAST_QUARTER
    | NEXT_QUARTER
    | NEXT_N_QUARTERS
    | LAST_N_QUARTERS
    | THIS_YEAR
    | LAST_YEAR
    | NEXT_YEAR
    | NEXT_N_YEARS
    | LAST_N_YEARS
    | THIS_FISCAL_QUARTER
    | LAST_FISCAL_QUARTER
    | NEXT_FISCAL_QUARTER
    | NEXT_N_FISCAL_QUARTERS
    | LAST_N_FISCAL_QUARTERS
    | THIS_FISCAL_YEAR
    | LAST_FISCAL_YEAR
    | NEXT_FISCAL_YEAR
    | NEXT_N_FISCAL_YEARS
    | LAST_N_FISCAL_YEARS
    // SOSL Keywords
    | FIND
    | EMAIL
    | NAME
    | PHONE
    | SIDEBAR
    | FIELDS
    | METADATA
    | PRICEBOOKID
    | NETWORK
    | SNIPPET
    | HIGHLIGHT
    | SPELL_CORRECTION
    | TARGET_LENGTH
    | DIVISION
    | RETURNING
    | LISTVIEW
    ;
