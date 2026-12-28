# Schemaless storage ORM atop PostgreSQL

This is an attempt at writing an ORM that can handle schemaless data and 
indexes that are secondary and have been created on the fly. 

Current design goals:

- tables are represented as models (like PrismaORM). The sample config explains 
the choices.
- a generator will use declarative configuration to generate boilerplate code 
that will have all the required functions to be used as a "query-builder" for 
running queries against a Postgres instance. It'll be a lot of string manipulation.
- as more tables will be created on the fly to represent secondary indices, support 
will be added for dynamic `LookUps`.
