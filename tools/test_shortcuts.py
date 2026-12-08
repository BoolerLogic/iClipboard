"""Check draft structure and variable references; this is not Apple runtime validation."""
import json
import plistlib
from generate_shortcuts import ROOT, LOCALES, MODES, action_output, output_text, workflow


def walk(value):
    yield value
    if isinstance(value, dict):
        for item in value.values():
            yield from walk(item)
    elif isinstance(value, list):
        for item in value:
            yield from walk(item)


count = 0
for language, locale in LOCALES.items():
    for shortcut_id in MODES:
        draft_path = ROOT / "shortcuts" / "unsigned" / language / (shortcut_id + ".shortcut")
        draft = plistlib.loads(draft_path.read_bytes())
        assert draft == workflow(shortcut_id, language), f"Regenerate the stale draft: {draft_path}"
        count += 1
        assert plistlib.loads(plistlib.dumps(draft)) == draft
        actions = draft["WFWorkflowActions"]
        seen = set()
        for action in actions:
            params = action["WFWorkflowActionParameters"]
            for node in walk(params):
                if isinstance(node, dict) and "OutputUUID" in node:
                    assert node["OutputUUID"] in seen, (language, shortcut_id, node)
            seen.add(params["UUID"])

        assert len(draft["WFWorkflowImportQuestions"]) == 2
        for index, question in enumerate(draft["WFWorkflowImportQuestions"], start=2):
            assert question["ActionIndex"] == index
            assert question["ParameterKey"] in actions[index]["WFWorkflowActionParameters"]
        assert actions[0]["WFWorkflowActionIdentifier"] == "is.workflow.actions.getwifi"
        wifi_params = actions[0]["WFWorkflowActionParameters"]
        assert wifi_params["WFNetworkDetailsNetwork"] == "Wi-Fi"
        assert wifi_params["WFWiFiDetail"] == "Network Name"
        wifi_check = actions[1]["WFWorkflowActionParameters"]
        assert wifi_check["WFCondition"] == 100
        assert wifi_check["WFInput"]["Variable"]["Value"]["OutputUUID"] == wifi_params["UUID"]
        assert any(
            action["WFWorkflowActionIdentifier"] == "is.workflow.actions.alert"
            and action["WFWorkflowActionParameters"]["WFAlertActionMessage"]["Value"]["string"] == locale["wifi_required"]
            for action in actions
        )
        assert "gettypeaction" not in json.dumps(draft)
        serialized = json.dumps(draft).lower()
        assert not any(word in serialized for word in ("authorization", "password", "contrase"))
        identifiers = [a["WFWorkflowActionIdentifier"] for a in actions]
        assert not any(i.endswith((".showresult", ".notification")) for i in identifiers)
        assert identifiers.count("is.workflow.actions.previewdocument") == (1 if shortcut_id == "save_iphone" else 0)
        assert identifiers[-2:] == ["is.workflow.actions.nothing", "is.workflow.actions.exit"]

        stack = []
        for action in actions:
            params = action["WFWorkflowActionParameters"]
            if action["WFWorkflowActionIdentifier"].endswith(".conditional"):
                group, flow_mode = params["GroupingIdentifier"], params["WFControlFlowMode"]
                if flow_mode == 0:
                    if params["WFCondition"] == 100:
                        assert "WFConditionalActionString" not in params
                    else:
                        variable_input = params["WFInput"]
                        assert variable_input["Type"] == "Variable"
                        variable = variable_input["Variable"]
                        assert variable["WFSerializationType"] == "WFTextTokenAttachment"
                        assert variable["Value"]["Type"] == "ActionOutput"
                        assert variable["Value"]["Aggrandizements"] == [
                            {"Type": "WFCoercionVariableAggrandizement",
                             "CoercionItemClass": "WFStringContentItem"}
                        ]
                        assert params["WFCondition"] == 4
                        comparison = params["WFConditionalActionString"]
                        if isinstance(comparison, str):
                            assert comparison in ("text", "image")
                        else:
                            assert shortcut_id in ("send", "save_pc")
                            assert comparison["WFSerializationType"] == "WFTextTokenString"
                            assert comparison["Value"]["string"] == "\ufffc"
                    stack.append(group)
                else:
                    assert stack and stack[-1] == group
                    if flow_mode == 2:
                        stack.pop()
        assert not stack

        requests = [i for i, a in enumerate(actions) if a["WFWorkflowActionIdentifier"].endswith(".downloadurl")]
        for i in requests:
            assert actions[i+1]["WFWorkflowActionParameters"]["WFDictionaryKey"] == "kind"

        if shortcut_id in ("send", "save_pc"):
            # Trace both upload paths. Only actual URL items go through Text;
            # images, RTF and ordinary text must still reach Base64 unchanged.
            clipboard_index = identifiers.index("is.workflow.actions.getclipboard")
            clipboard = actions[clipboard_index]
            transfer = actions[clipboard_index + 1:requests[0]]
            assert [a["WFWorkflowActionIdentifier"].rsplit(".", 1)[-1] for a in transfer] == [
                "getitemtype", "url", "getitemtype", "conditional", "gettext",
                "base64encode", "conditional", "base64encode", "conditional",
            ]
            actual_type, reference, reference_type, branch, url_text, url_encode, otherwise, raw_encode, end = transfer
            assert actual_type["WFWorkflowActionParameters"]["WFInput"] == action_output(clipboard)
            assert reference["WFWorkflowActionParameters"]["WFURLActionURL"] == "https://example.invalid/"
            assert reference_type["WFWorkflowActionParameters"]["WFInput"] == action_output(reference)
            branch_params = branch["WFWorkflowActionParameters"]
            assert branch_params["WFInput"]["Variable"]["Value"]["OutputUUID"] == actual_type["WFWorkflowActionParameters"]["UUID"]
            # Both sides are computed by Get Type on this device. No translated
            # names such as URL, Text, Image or Imagen are used in the comparison.
            assert branch_params["WFConditionalActionString"] == output_text(reference_type)
            assert url_text["WFWorkflowActionParameters"]["WFTextActionText"] == output_text(clipboard, force_text=True)
            assert url_encode["WFWorkflowActionParameters"]["WFInput"] == action_output(url_text)
            assert raw_encode["WFWorkflowActionParameters"]["WFInput"] == action_output(clipboard)
            for encode in (url_encode, raw_encode):
                assert encode["WFWorkflowActionParameters"]["WFEncodeMode"] == "Encode"
                assert encode["WFWorkflowActionParameters"]["WFBase64LineBreakMode"] == "None"
            for control, mode in ((branch, 0), (otherwise, 1), (end, 2)):
                params = control["WFWorkflowActionParameters"]
                assert params["WFControlFlowMode"] == mode
                assert params["GroupingIdentifier"] == branch_params["GroupingIdentifier"]
            assert actions[requests[0]]["WFWorkflowActionParameters"]["WFRequestVariable"] == action_output(end)
            # The URL reference never reaches an encoder or a network action.
            assert len(requests) == 1
            request = actions[requests[0]]["WFWorkflowActionParameters"]
            assert request["WFHTTPMethod"] == "POST"
            assert request["WFHTTPBodyType"] == "File"
            assert request["WFURL"]["Value"]["string"] == (
                "\ufffc/v1/clipboard" if shortcut_id == "send" else "\ufffc/v1/files"
            )
        else:
            assert "is.workflow.actions.getitemtype" not in identifiers

        questions = draft["WFWorkflowImportQuestions"]
        assert questions[0]["Text"] == locale["host_question"]
        assert questions[1]["Text"] == locale["port_question"]
        assert draft["WFWorkflowName"] == locale["names"][shortcut_id]

        if shortcut_id == "save_iphone":
            name_index = identifiers.index("is.workflow.actions.setitemname")
            save_index = identifiers.index("is.workflow.actions.documentpicker.save")
            name_params = actions[name_index]["WFWorkflowActionParameters"]
            save_params = actions[save_index]["WFWorkflowActionParameters"]
            assert name_params["WFName"] == "clipboard"
            assert save_params["WFInput"]["Value"]["OutputUUID"] == name_params["UUID"]
            assert "is.workflow.actions.getparentdirectory" not in identifiers
            assert "is.workflow.actions.openin" not in identifiers
assert count == 8
print("8 shortcut drafts: English and Spanish metadata, plist structure and action references are valid.")
