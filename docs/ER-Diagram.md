# Hospital Middleware ER Diagram

```mermaid
erDiagram

    STAFFS {

        bigint id PK

        string username UK

        string password

        string hospital

        datetime created_at

        datetime updated_at
    }

    PATIENTS {

        bigint id PK

        string first_name_th

        string middle_name_th

        string last_name_th

        string first_name_en

        string middle_name_en

        string last_name_en

        string date_of_birth

        string patient_hn

        string national_id

        string passport_id

        string phone_number

        string email

        string gender

        string hospital

        datetime created_at

        datetime updated_at
    }

    STAFFS ||--o{ PATIENTS : hospital
```

---

# Relationship Description

- Staff members can search patient records only within their own hospital.
- The relationship between **Staff** and **Patient** is determined by the `hospital` field.
- Staff do not directly own patient records.
- Patient information may be retrieved from either the local PostgreSQL database or an external Hospital HIS API.

---

# Constraints

## Staff

- `id` is the Primary Key.
- `username` must be unique.
- Each staff account belongs to exactly one hospital.

## Patient

- `id` is the Primary Key.
- A patient can be identified using one of the following fields:
  - `national_id`
  - `passport_id`
  - `patient_hn`
- Patient records are logically separated by the `hospital` field.
- Patient information can be cached locally after being retrieved from the Hospital HIS API.