create table if not exists users (
   id                   serial               not null,
   username             varchar(50)          not null,
   email                varchar(255)         not null,
   password             varchar(255)         not null,
   created_at           timestamp            not null default CURRENT_TIMESTAMP,
   updated_at           timestamp            not null default CURRENT_TIMESTAMP,
   constraint PK_USERS primary key (id),
   constraint AK_KEY_2_USERS unique (username),
   constraint AK_KEY_3_USERS unique (email)
);

create table if not exists posts (
   id                   serial               not null,
   title                varchar(200)         not null,
   content              text                 not null,
   author_id            integer              not null,
   created_at           timestamp            not null default CURRENT_TIMESTAMP,
   updated_at           timestamp            not null default CURRENT_TIMESTAMP,
   constraint PK_POSTS primary key (id)
);

/*==============================================================*/
/* Index: Index_1                                               */
/*==============================================================*/
create  index if not exists Index_1 on posts (
author_id
);

/*==============================================================*/
/* Index: Index_3                                               */
/*==============================================================*/
create  index if not exists Index_3 on posts (
created_at
);


DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_posts_reference_users' -- Replace with your desired constraint name
    ) THEN

		alter table posts
		   add constraint fk_posts_reference_users foreign key (author_id)
		      references users (id)
		      on delete cascade on update restrict;

    END IF;
END $$;


create table if not exists comments (
   id                   INT4                 not null,
   content              text                 not null,
   post_id              integer              not null,
   author_id            integer              not null,
   created_at           timestamp            not null default CURRENT_TIMESTAMP,
   updated_at           timestamp            not null default CURRENT_TIMESTAMP,
   constraint PK_COMMENTS primary key (id)
);

/*==============================================================*/
/* Index: Index_2                                               */
/*==============================================================*/
create  index if not exists Index_2 on comments (
post_id
);


DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_comments_reference_users' -- Replace with your desired constraint name
    ) THEN

		alter table comments
		   add constraint fk_comments_reference_users foreign key (author_id)
		      references users (id)
		      on delete cascade on update restrict;

    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_comments_reference_posts' -- Replace with your desired constraint name
    ) THEN

		alter table comments
		   add constraint fk_comments_reference_posts foreign key (post_id)
		      references posts (id)
		      on delete cascade on update restrict;

    END IF;
END $$;
