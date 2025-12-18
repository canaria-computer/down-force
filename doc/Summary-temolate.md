# Phishing Report
Report ID: ${REPORT_ID}
Created At: ${GENERATED_AT_UTC}

## Target Information
- Impersonated Brand: ${BRAND}
- Legitimate Domain: ${LEGITIMATE_DOMAIN}
- Legitimate URL: ${LEGITIMATE_URL}
- Phishing URL: ${PHISHING_URL}
- IP address
  - IPv4:
    - ${DOMAIN_IPV4}
  - IPv6:
    - ${DOMAIN_IPV6}
- Phishing Site Infrastructure & Redirect Chain
- 1. URL: ${EACH_URL}
   - DNS Resolution
     - A: ${DNS_A_RECORDS}
     - AAAA: ${DNS_AAAA_RECORDS}
     - HTTPS: ${DNS_HTTPS_RECORDS_IF_AVAILABLE}
     - SVCB: ${DNS_SVCB_RECORDS_IF_AVAILABLE}
     - ASN: ${ASN}
     - ISP: ${ISP}
     - Hosting Provider: ${HOSTING_PROVIDER}
- 2. ...

## Access & Testing Details
- Timestamp: ${ACCESS_TIMESTAMP}
- Access From: ${ACCESS_IPV4} / ${ACCESS_IPV6}
- Location: ${ACCESS_LOCATION}
- User Agents Tested:
  - ${UA_LIST_WITH_RESULTS}
- Access Control Analysis (IF Each exists)
  - User-Agent Filtering: ${UA_FILTERING_RESULTS}
  - Geographical Restrictions: ${GEO_RESTRICTION_RESULTS}
  - IPv4/IPv6 Selective Response: ${IPV4_IPV6_SELECTIVE_RESPONSE_RESULTS}
  - Referer Header Requirements: ${REFERER_HEADER_REQUIREMENTS_RESULTS}
  - Automation Detection: Possible
  - Non-deterministic Redirects: ${REDIRECT_DESCRIPTION}
  - Extremely Slow Response: ${SLOW_CONNECTION_DETAILS}
- Evidence
  - Screenshots: ${SCREENSHOT_COUNT} files captured
  - HAR Files: ${HAR_COUNT} network traces available
  - Initial HTML: ${HTML_COUNT} source files preserved  

## Information Sharing & Consent

Third-party sharing: Agree
Identity disclosure (third parties): Agree
Site owner notification: Agree
Identity disclosure (site owner): ${CONSENT_IDENTITY_SITE_OWNER}
