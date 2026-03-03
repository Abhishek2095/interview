Background
A growing B2B SaaS company serves hundreds of enterprise clients. Each client (tenant) has their own set of users, resources, and access policies. The platform needs a centralized authorization system that can answer one fundamental question in real-time:

"Is this user allowed to perform this action on this resource?"

Requirements
Functional

Support Role-Based Access Control (RBAC) — users are assigned roles, roles have permissions
Support resource-level permissions — access can be scoped to specific resources (e.g., a specific document, not all documents)
Tenants can define their own roles and permissions
Support permission inheritance — roles can inherit from other roles
An admin can grant or revoke access in real-time

Non-Functional

Authorization checks must be very low latency (think: this is called on every API request)
The system must be highly available
Assume millions of authorization checks per day

Out of Scope

Authentication (assume you receive a verified user_id)
UI for policy management

===========================================================
Base Model {ID, created_at, updated_at, deleted_at}
tenant {<Base Model> name}
User {<Base Model> name tenantID}
resource {<Base Model> tenanID, resource_type}
Role {<Base Model> name, tenantID, permissionID}
Permission {<Base Model>, name, tenantID, resourceType, resourceID, accessLevel<admin, read, write>}
RoleMap {<Base Model>, userID, roleID}

since role has tenantID and permission need not tenantID.
    - we should still have it for direct update to permission, we would need to match tenantID at that time

crud on all. 
    - handler layer(only decode request, encode repsonse)
    - service layer (validate using go-playfround/validator), repo calls, all service functions are single responsibility.
resourceID can support wildcard *, which means all resource of that type.

Roles can support inheritance
    - we can have write amplification, we can find all final permission needed on role and have better perfomance when checking permission. but this will fail if we change the role from which it is being inherited as we will have high amplification for update/delete in such cases.
    - so role can have accessID which can be permissionID or roleID. Our application should be able to recursively check which permissionthis decomposes to. To make this bit easier we can add type column also telling if this is role or permission which will allow us to look in correct table.

High level orchestration view(in /internal/app)
    user:123 wants to perform read on doc:456 in tenant:acme
        - user:123 exists in our system
        - user:123 belongs to tenant:acme
        - fetch roles of user:123. decompose all roles into permission. cache role->permission and check this on next usage. cache all the possible combination that are found on this traversing operation
        - find permission which have same resourceType and resourceID is either * or as in request.
