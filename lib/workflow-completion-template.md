# Workflow Completion Template

**Purpose:** Reusable template for workflows to display contextual "What's Next?" guidance

**Version:** 1.0.0

---

## Usage in Workflows

Add this section at the end of your workflow execution (after generating the final report):

```markdown
---

## 🎉 Workflow Complete: [WORKFLOW_NAME]

**Status:** ✅ Completed Successfully
**Duration:** [ACTUAL_DURATION]
**Outputs Created:** [NUMBER] files

---

## 📁 What Was Created

[LIST_OF_CREATED_FILES_AND_ARTIFACTS]

---

## 🎯 What's Next?

[CONTEXTUAL_RECOMMENDATIONS_BASED_ON_WORKFLOW]

---

## 🗺️ Full Navigation Guide

For complete workflow navigation, see: [WORKFLOW-NAVIGATION-GUIDE.md](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
```

---

## Template Variables by Workflow

### setup-wizard

```markdown
## 🎯 What's Next?

### Recommended (Choose One):

1. **Start Developing Features** 🚀
   ```bash
   /dev-story
   ```
   - Implement your first user story
   - Guided by 5 expert agents
   - Auto quality checks + E2E tests
   - **Best for:** You have a feature in mind

2. **Plan Your Product** 📋
   ```bash
   /product-brief
   ```
   - Define product vision and goals
   - Create MVP feature list
   - Document success metrics
   - **Best for:** You want to formalize your roadmap

3. **Explore Your Application** 🔍
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080/swagger
   - Read `SETUP-REPORT.md` for details
   - **Best for:** Understanding what was created

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Beginner Guide](../docs/BEGINNER-GUIDE.md)
- [Architecture Decisions](./architecture.md)
```

---

### dev-story

```markdown
## 🎯 What's Next?

### Recommended (Choose One):

1. **Code Review Before Merge** 👀
   ```bash
   /code-review
   ```
   - Expert review by 4 agents
   - Architecture compliance check
   - Code quality validation
   - **Best for:** Feature complete, ready to merge

2. **Continue Building** 🔨
   ```bash
   /dev-story
   ```
   - Implement next user story
   - Build on existing codebase
   - Keep iterating
   - **Best for:** More features to implement

3. **Run Security Audit** 🔒
   ```bash
   /security-audit
   ```
   - Comprehensive security scan
   - OWASP Top 10 check
   - Dependency vulnerabilities
   - **Best for:** Made auth/payment/DB changes

4. **Run Performance Audit** ⚡
   ```bash
   /performance-audit
   ```
   - Analyze backend, frontend, database
   - Identify bottlenecks
   - Get optimization recommendations
   - **Best for:** App feels slow or pre-launch

### What Just Happened:
- ✅ Feature implemented
- ✅ Quality gate passed (score ≥ 85)
- ✅ E2E tests verified
- ✅ Security audit [PASSED/SKIPPED]
- ✅ Context updated

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Code Review Guide](../docs/CODE-REVIEW.md)
- [Next Development Iteration](#after-dev-story)
```

---

### product-brief

```markdown
## 🎯 What's Next?

### Recommended (Choose One):

1. **Design Technical Architecture** 🏗️
   ```bash
   /architecture
   ```
   - Design 4-layer Clean Architecture
   - Create ERD diagrams
   - Define API specifications
   - **Best for:** You want custom architecture

2. **Create Project Immediately** 🚀
   ```bash
   /setup-wizard
   ```
   - Use default Clean Architecture
   - Auto-generated ERD
   - Standard tech stack (Go + Svelte + PostgreSQL)
   - **Best for:** Trust defaults, move fast

3. **Brainstorm More Ideas** 💡
   ```bash
   /brainstorming
   ```
   - Explore alternative approaches
   - Use creative techniques
   - Refine your vision
   - **Best for:** Want to explore more before committing

### What Just Happened:
- ✅ Product vision defined
- ✅ MVP features identified
- ✅ Success metrics documented
- ✅ Target users clarified

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Architecture Workflow](#after-product-brief)
- [Setup Wizard](#setup-wizard)
```

---

### architecture

```markdown
## 🎯 What's Next?

### Recommended (Choose One):

1. **Create Project** 🏗️
   ```bash
   /setup-wizard
   ```
   - Generate project structure based on architecture
   - Implement Clean Architecture layers
   - Setup Docker + PostgreSQL + services
   - **Best for:** You don't have a project yet

2. **Start Implementing Features** 🚀
   ```bash
   /dev-story
   ```
   - Implement first user story
   - Follow architecture guidelines
   - Consult `arch-enforcer` agent
   - **Best for:** Project already exists, ready to build

3. **Validate Architecture** ✅
   ```bash
   /specops/core/agents/arch-enforcer
   ```
   - Review Clean Architecture compliance
   - Validate layer dependencies
   - Get expert feedback
   - **Best for:** Want validation before starting

### What Just Happened:
- ✅ Clean Architecture designed (4 layers)
- ✅ ERD diagrams created
- ✅ API specifications defined
- ✅ Technology stack documented

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Setup Wizard](#after-architecture)
- [Clean Architecture Guide](../docs/CLEAN-ARCHITECTURE.md)
```

---

### code-review

```markdown
## 🎯 What's Next?

### Based on Review Status:

#### ✅ APPROVED
**Congratulations! Your code is ready to merge.**

1. **Merge to Main** 🎉
   ```bash
   git checkout main
   git merge feature-branch
   git push origin main
   ```
   - Deploy to production (if ready)
   - Start next feature with `/dev-story`

#### ⚠️ CHANGES REQUESTED
**Please address the review comments.**

2. **Fix Requested Changes** 🔧
   ```bash
   /dev-story
   ```
   - Address review comments
   - Implement requested changes
   - Re-run `/code-review` when done

#### ❌ REJECTED
**Significant changes needed.**

3. **Refactor** 🏗️
   ```bash
   /dev-story
   ```
   - Significant refactoring needed
   - Consult expert agents
   - Redesign approach

### What Just Happened:
- ✅ Architecture compliance checked
- ✅ Code quality reviewed (Go, Svelte, PostgreSQL)
- ✅ Best practices validated
- ✅ Review status: [APPROVED/CHANGES_REQUESTED/REJECTED]

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Review Comments](./code-review-report.md)
- [Development Loop](#after-code-review)
```

---

### security-audit

```markdown
## 🎯 What's Next?

### Based on Security Score:

#### 🔴 CRITICAL Issues Found (Blocking)
**Deployment BLOCKED until critical issues are fixed.**

1. **Fix CRITICAL Issues Immediately** 🚨
   ```bash
   /dev-story
   ```
   - Address all CRITICAL vulnerabilities
   - Re-run security audit to verify
   - Do NOT deploy to production

#### 🟡 HIGH Issues Found
**High priority fixes needed.**

2. **Fix HIGH Issues** ⚠️
   ```bash
   /dev-story
   ```
   - Create remediation plan
   - Implement security fixes
   - Test improvements
   - Re-run security audit

#### 🟢 All Clear (Score ≥ 85)
**Security looks good!**

3. **Continue Development** ✅
   ```bash
   /dev-story
   ```
   - Build next feature
   - Security audit will run conditionally
   - Keep up the good work

### Optional Next Steps:

4. **Code Review** 👀
   ```bash
   /code-review
   ```
   - Expert review of security fixes
   - Validate remediation
   - **Best for:** Security fixes implemented

5. **Performance Audit** ⚡
   ```bash
   /performance-audit
   ```
   - Check performance after security fixes
   - Ensure no performance regression
   - **Best for:** Pre-production check

### What Just Happened:
- ✅ OWASP Top 10 checked
- ✅ Dependency vulnerabilities scanned
- ✅ Secret detection completed
- ✅ Compliance validated (PCI-DSS, GDPR, HIPAA)
- Security Score: [SCORE]/100

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Security Report](./security-report.md)
- [Security Best Practices](../docs/SECURITY-AUDIT.md)
```

---

### performance-audit

```markdown
## 🎯 What's Next?

### Based on Performance Score:

#### 🔴 Poor Performance (Score < 70)
**Optimization needed before production.**

1. **Optimize Performance** 🚀
   ```bash
   /dev-story
   ```
   - Implement optimization recommendations
   - Add database indexes
   - Fix N+1 queries
   - Code splitting for large bundles
   - Image optimization
   - **Re-run audit after fixes**

#### 🟡 Acceptable Performance (Score 70-85)
**Room for improvement.**

2. **Optional Optimizations** 💡
   ```bash
   /dev-story
   ```
   - Cherry-pick high-impact optimizations
   - Address critical bottlenecks
   - Re-run audit to measure impact

#### 🟢 Great Performance (Score ≥ 85)
**Performance looks good!**

3. **Continue Development** ✅
   ```bash
   /dev-story
   ```
   - Build next feature
   - Run performance audit periodically
   - Keep monitoring metrics

### What Just Happened:
- ✅ Backend performance analyzed
- ✅ Frontend metrics measured (LCP, FID, CLS)
- ✅ Database queries audited (N+1, indexes)
- ✅ Infrastructure checked
- Performance Score: [SCORE]/100

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Performance Report](./performance-report.md)
- [Optimization Guide](../docs/PERFORMANCE-AUDIT.md)
```

---

### quality-gate

```markdown
## 🎯 What's Next?

### Automatic (Part of dev-story):

1. **E2E Verification** 🧪
   - Automatically runs next in dev-story workflow
   - Tests all critical user journeys
   - BLOCKING if tests fail

### Manual (If running standalone):

2. **Run E2E Tests** 🧪
   ```bash
   /e2e-verification
   ```
   - Verify user journeys
   - Ensure functionality works
   - **Best for:** Running quality-gate standalone

3. **Fix Quality Issues** 🔧
   ```bash
   /dev-story
   ```
   - Address flagged anti-patterns
   - Improve code quality
   - Re-run quality gate
   - **Best for:** Quality score < 85

### What Just Happened:
- ✅ Multi-expert code review completed
- ✅ Auto-fixes applied (formatting, lint)
- ✅ Anti-patterns detected and flagged
- Quality Score: [SCORE]/100

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Quality Report](./quality-report.md)
- [Development Loop](#iterative-development-loop)
```

---

### e2e-verification

```markdown
## 🎯 What's Next?

### Automatic (Part of dev-story):

1. **Security Audit** 🔒
   - Automatically runs if sensitive files changed:
     - Authentication files
     - Payment/billing files
     - Database migrations
     - Security-related files

### Manual (If running standalone):

2. **Code Review** 👀
   ```bash
   /code-review
   ```
   - Expert review before merge
   - Architecture compliance
   - Code quality validation
   - **Best for:** E2E passed, ready for review

3. **Fix E2E Failures** 🔧
   ```bash
   /dev-story
   ```
   - Address failing tests
   - Re-run E2E verification
   - **Best for:** Tests failed (BLOCKING)

### What Just Happened:
- ✅ E2E tests executed with Playwright
- ✅ Critical user journeys verified
- ✅ Screenshots captured (on failures)
- Test Results: [PASSED/FAILED]

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [E2E Report](./e2e-report.md)
- [E2E Testing Guide](../docs/E2E-TESTING.md)
```

---

### brainstorming

```markdown
## 🎯 What's Next?

### Recommended (Choose One):

1. **Create Product Brief** 📋
   ```bash
   /product-brief
   ```
   - Formalize best ideas
   - Define product vision
   - Create MVP feature list
   - **Best for:** You have clarity on your product

2. **Brainstorm More** 💡
   ```bash
   /brainstorming
   ```
   - Explore alternative techniques
   - Refine concepts further
   - Generate more ideas
   - **Best for:** Need more exploration

3. **Design Thinking** 🎨
   ```bash
   /design-thinking
   ```
   - Human-centered design process
   - Empathize → Define → Ideate → Prototype → Test
   - **Best for:** Building user-focused products

### What Just Happened:
- ✅ Brainstorming session completed
- ✅ [NUMBER] ideas generated
- ✅ Best concepts selected
- ✅ Creative frameworks applied

### Quick Links:
- [All Workflows](../docs/WORKFLOW-NAVIGATION-GUIDE.md)
- [Product Brief Workflow](#after-brainstorming)
- [Creative Techniques](../docs/BRAINSTORMING.md)
```

---

## Integration Instructions

### For Workflow Authors

1. **Add at the end of your workflow:**
   ```markdown
   ---

   [COPY APPROPRIATE TEMPLATE FROM ABOVE]

   ---
   ```

2. **Customize the template:**
   - Replace `[WORKFLOW_NAME]` with actual workflow name
   - Replace `[ACTUAL_DURATION]` with measured duration
   - Replace `[NUMBER]` with actual counts
   - Update status indicators (✅/⚠️/❌)
   - Add workflow-specific outputs

3. **Test the navigation:**
   - Ensure links work
   - Verify recommendations make sense
   - Test with beginner users

### For Claude

When executing a workflow:

1. **Detect which workflow is running**
2. **Load appropriate template** from this file
3. **Populate template variables** with actual data
4. **Display at end of workflow execution**
5. **Ensure links are clickable** in the output

---

## Template Versioning

**Current Version:** 1.0.0
**Last Updated:** 2025-11-18

**Changelog:**
- v1.0.0 (2025-11-18): Initial release with 10 workflow templates

---

## Contributing

When adding new workflows:

1. Add a new template section to this file
2. Follow the existing structure (What's Next? + What Just Happened + Quick Links)
3. Test with users at all experience levels (beginner/intermediate/advanced)
4. Update WORKFLOW-NAVIGATION-GUIDE.md with the new workflow

---

*Workflow Completion Template - SpecOps v2*
*Part of the Workflow Navigation System*
