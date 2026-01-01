Email_Subject: Phising Abuse Report - ${SAFE_AND_REVERSIBLE_SHARING_OF_MALICIOUS_URL} | Target:${BRAND} #CaseID=${REPORT_ID}
Email_MESSAGE-ID_HEADER:  ${Email_MESSAGE-ID_HEADER}
---
# Phishing Report and Takedown Request

**Report ID:** ${REPORT_ID}
**Created At:** 
- UTC: ${GENERATED_AT_UTC}
- Reporter Local: ${GENERATED_AT_COMPUTER_LOCALE}

Dear Abuse Team,

I am reporting a phishing site that is impersonating [${BRAND}](${LEGITIMATE_URL}) in an attempt to steal credentials. Could you please review this case and take appropriate action?

## Target Information

- **Impersonated Brand:** ${BRAND}
- **Legitimate Domain:** ${LEGITIMATE_DOMAIN}
- **Legitimate URL:** ${LEGITIMATE_URL}
- **Phishing URL:** ${PHISHING_URL}

## Access Details

Access information is provided below:

- **Timestamp:** ${ACCESS_TIMESTAMP}
- **Access From IPv4:** ${ACCESS_IPV4}
- **Access From IPv6:** ${ACCESS_IPV6}
- **Location:** ${ACCESS_LOCATION}
- **ASN / ISP:** ${ACCESS_ASN} / ${ACCESS_ISP}
- **User Agents Tested:**
  ${UA_LIST_WITH_RESULTS}

## Phishing Site Infrastructure

${FOR_EACH_DOMAIN_IN_REDIRECT_CHAIN}

### Domain: ${DOMAIN_NAME}

URL: ${EACH_URL}

**DNS Resolution:**
- A Record: ${DNS_A_RECORDS}
- AAAA Record: ${DNS_AAAA_RECORDS}
- CNAME Record: ${DNS_CNAME_RECORDS}
- HTTPS Record: ${DNS_HTTPS_RECORDS_IF_AVAILABLE}
- SVCB Record: ${DNS_SVCB_RECORDS_IF_AVAILABLE}

**IP Addresses:**
- IPv4: ${DOMAIN_IPV4}
- IPv6: ${DOMAIN_IPV6}

**Hosting Information:**
- ASN: ${DOMAIN_HOSTING_ASN}
- ISP: ${DOMAIN_HOSTING_ISP}
- Country: ${DOMAIN_HOSTING_COUNTRY}

${END_FOR_EACH_DOMAIN}

## Redirect Chain

${REDIRECT_CHAIN_DETAILS}

## Evidence

${IF_SCREENSHOTS_EXIST}Screenshots: ${SCREENSHOT_COUNT} files captured${END_IF}
${IF_HAR_EXIST}HAR Files: ${HAR_COUNT} network traces available${END_IF}
${IF_HTML_EXIST}Initial HTML: ${HTML_COUNT} source files preserved${END_IF}

${IF_ANY_EVIDENCE}All evidence files are included in this report package.${END_IF}

---

## Access Control Analysis

${IF_ACCESS_CONTROL_SECTION_NEEDED}

The phishing site may implement access control mechanisms to evade automated detection. The following observations were made:

- **User-Agent Filtering:**
  ${UA_FILTERING_RESULTS}

${IF_GEO_RESTRICTION_SUSPECTED}
- **Geographic Restrictions:** Possible (access tested from: ${COUNTRY_CODE})
  ${MANUAL_GEO_NOTES}
${END_IF}

${IF_IP_VERSION_FILTERING}
- **IPv4/IPv6 Selective Response:** ${IP_VERSION_FILTERING_DETAILS}
${END_IF}

${IF_DNS_RESTRICTION}
- **DNS Record Restrictions:** ${DNS_RESTRICTION_DETAILS}
${END_IF}

${IF_REFERER_REQUIRED}
- **Referer Header Requirements:** ${REFERER_DETAILS}
${END_IF}

${IF_PARAM_REQUIRED}
- **URL Parameter Requirements:** ${PARAM_DETAILS}
${END_IF}

${IF_AUTOMATION_SUSPECTED}
- **Automation Detection:** Possible
  ${MANUAL_AUTOMATION_NOTES}
${END_IF}

${IF_CONTENT_DIFFERENCE}
- **Static vs Dynamic Content:** ${CONTENT_DIFFERENCE_DETAILS}
${END_IF}

${END_IF_ACCESS_CONTROL_SECTION_NEEDED}

## Evidence Collection Issues

${IF_COLLECTION_ISSUES_EXIST}

The following issues were encountered during evidence collection:

${IF_TIMEOUT_ISSUES}
- **Connection Timeout:** ${TIMEOUT_DETAILS}
  - Occurrences: ${TIMEOUT_COUNT} times out of ${ATTEMPT_COUNT} attempts
  - Average response time: ${AVG_RESPONSE_TIME}
  - Details: ${TIMEOUT_DESCRIPTION}
${END_IF}

${IF_RANDOM_REDIRECT}
- **Non-deterministic Redirects:** ${REDIRECT_DESCRIPTION}
  - Reproducibility: ${REPRODUCIBILITY_LEVEL}
  - Observed behaviors: ${OBSERVED_BEHAVIORS}
  - Details: ${REDIRECT_DETAILS}
${END_IF}

${IF_SLOW_CONNECTION}
- **Extremely Slow Response:** ${SLOW_CONNECTION_DETAILS}
  - Average response time: ${AVG_RESPONSE_TIME}
  - This may be an intentional evasion technique.
${END_IF}

${IF_INCOMPLETE_EVIDENCE}
**Note:** Due to the above issues, the collected evidence may be incomplete. However, the available evidence clearly demonstrates the phishing nature of this site.
${END_IF}

${END_IF_COLLECTION_ISSUES_EXIST}

---

## Additional Evidence

${MANUAL_ADDITIONAL_EVIDENCE_SECTION}

---

## Abuse Contacts and Information shared

### Contact

${ABUSE_CONTACTS_LIST}

### Information Sharing & Consent

**Third-party sharing:** I consent to sharing this report and its contents with relevant parties (e.g., hosting providers, ISPs, CERTs, research or victim support organizations) for mitigation and investigation purposes.

**Identity disclosure (third parties):** 
${IF_CONSENT_IDENTITY_THIRD_PARTIES_IS_TRUE}
I agree to share my name and contact information.
${END_IF}

${IF_CONSENT_IDENTITY_THIRD_PARTIES_IS_FALSE}
I do not agree to share my name and contact information.
${END_IF}

**Site owner notification:** I consent to notifying the site owner or operator if required for abuse handling.

**Identity disclosure (site owner):**  
${IF_CONSENT_IDENTITY_SITE_OWNER_IS_TRUE}
I agree to share my name and contact information.
${END_IF}

${IF_CONSENT_IDENTITY_SITE_OWNER_IS_FALSE}
I do not agree to share my name and contact information.
${END_IF}

---

**Note:** Report ID: ${REPORT_ID}
