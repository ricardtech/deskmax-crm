CREATE TABLE IF NOT EXISTS "quick_replies" (
	"id" uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
	"tenant_id" uuid NOT NULL REFERENCES "tenants"("id") ON DELETE cascade,
	"shortcut" varchar(60) NOT NULL,
	"title" varchar(150) NOT NULL,
	"message" text NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL
);
--> statement-breakpoint
CREATE UNIQUE INDEX IF NOT EXISTS "quick_replies_tenant_shortcut_unique_idx" ON "quick_replies" ("tenant_id", "shortcut");
--> statement-breakpoint
ALTER TABLE "users" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "whatsapp_instances" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "queues" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "contacts" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "tickets" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "messages" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "kanban_cards" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "kanban_lanes" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "knowledge_documents" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "campaigns" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "flows" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "auth_sessions" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
ALTER TABLE "quick_replies" ENABLE ROW LEVEL SECURITY;
--> statement-breakpoint
DO $$
DECLARE
	tbl text;
BEGIN
	FOREACH tbl IN ARRAY ARRAY[
		'users',
		'whatsapp_instances',
		'queues',
		'contacts',
		'tickets',
		'messages',
		'kanban_cards',
		'kanban_lanes',
		'knowledge_documents',
		'campaigns',
		'flows',
		'auth_sessions',
		'quick_replies'
	]
	LOOP
		EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
		EXECUTE format(
			'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.current_tenant_id'', true), '''') IS NULL OR tenant_id::text = current_setting(''app.current_tenant_id'', true)) WITH CHECK (NULLIF(current_setting(''app.current_tenant_id'', true), '''') IS NULL OR tenant_id::text = current_setting(''app.current_tenant_id'', true))',
			tbl
		);
	END LOOP;
END $$;
